package app

import (
	"bytes"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

func transformProviderVersionsReplacement(parsed *parsedFile, constraints map[string]string) ([]byte, []transformChange, []transformDiagnostic) {
	edits, changes, diagnostics := providerVersionEdits(parsed, constraints)
	candidate := applySourceEdits(parsed.source, edits)
	if diagnostic := validateProviderVersionsReplacement(parsed, candidate, constraints); diagnostic != nil {
		return bytes.Clone(parsed.source), nil, append(diagnostics, *diagnostic)
	}
	return candidate, changes, diagnostics
}

func providerVersionEdits(parsed *parsedFile, constraints map[string]string) ([]sourceEdit, []transformChange, []transformDiagnostic) {
	root, ok := parsed.body.(*hclsyntax.Body)
	if !ok {
		return nil, nil, []transformDiagnostic{{Reason: "unsupported provider version replacement body syntax"}}
	}

	var edits []sourceEdit
	var changes []transformChange
	var diagnostics []transformDiagnostic
	for _, terraformBlock := range root.Blocks {
		if terraformBlock.Type != "terraform" || parsed.ruleIgnored("replace_provider_versions", terraformBlock) {
			continue
		}
		for _, requiredProviders := range terraformBlock.Body.Blocks {
			if requiredProviders.Type != "required_providers" {
				continue
			}
			for _, element := range syntaxElements(requiredProviders.Body) {
				provider := element.attribute
				if provider == nil {
					continue
				}
				sourceExpr, versionExpr, diagnostic := requiredProviderVersionExpressions(provider.Expr)
				if diagnostic != nil {
					if diagnostic.Subject.Filename == "" {
						diagnostic.Subject = provider.Expr.Range()
					}
					diagnostics = append(diagnostics, *diagnostic)
					continue
				}
				if sourceExpr == nil || versionExpr == nil {
					continue
				}
				source, supported := quotedStringLiteral(sourceExpr, parsed.source)
				if !supported {
					continue
				}
				constraint, configured, ambiguous := providerVersionConstraint(source, constraints)
				if ambiguous {
					diagnostics = append(diagnostics, transformDiagnostic{
						Subject: sourceExpr.Range(),
						Reason:  "multiple provider version constraints match this source ignoring case",
					})
					continue
				}
				if !configured {
					continue
				}
				current, supported := quotedStringLiteral(versionExpr, parsed.source)
				if !supported {
					diagnostics = append(diagnostics, transformDiagnostic{
						Subject: versionExpr.Range(),
						Reason:  "provider version replacement requires a static quoted string",
					})
					continue
				}
				if current == constraint {
					continue
				}
				expressionRange := versionExpr.Range()
				edits = append(edits, sourceEdit{
					start: expressionRange.Start.Byte,
					end:   expressionRange.End.Byte,
					text:  hclwrite.TokensForValue(cty.StringVal(constraint)).Bytes(),
				})
				changes = append(changes, transformChange{
					Subject: expressionRange,
					Rule:    "terraform/replace-provider-version",
					Reason:  "replace provider version for " + source,
				})
			}
		}
	}
	return edits, changes, diagnostics
}

func providerVersionConstraint(source string, constraints map[string]string) (string, bool, bool) {
	var constraint string
	found := false
	for configuredSource, configuredConstraint := range constraints {
		if !strings.EqualFold(configuredSource, source) {
			continue
		}
		if found && constraint != configuredConstraint {
			return "", false, true
		}
		constraint = configuredConstraint
		found = true
	}
	return constraint, found, false
}

func requiredProviderVersionExpressions(expression hclsyntax.Expression) (hclsyntax.Expression, hclsyntax.Expression, *transformDiagnostic) {
	object, ok := expression.(*hclsyntax.ObjectConsExpr)
	if !ok {
		if isLegacyProviderRequirement(expression) {
			return nil, nil, nil
		}
		return nil, nil, &transformDiagnostic{Reason: "provider requirement is neither an object nor a legacy string"}
	}

	var sourceExpr hclsyntax.Expression
	var versionExpr hclsyntax.Expression
	for _, item := range object.Items {
		key, ok := staticObjectKey(item.KeyExpr)
		if !ok {
			return nil, nil, &transformDiagnostic{Subject: item.KeyExpr.Range(), Reason: "provider requirement contains a dynamic key"}
		}
		switch key {
		case "source":
			if sourceExpr != nil {
				return nil, nil, &transformDiagnostic{Subject: item.KeyExpr.Range(), Reason: "provider requirement contains a duplicate source key"}
			}
			sourceExpr = item.ValueExpr
		case "version":
			if versionExpr != nil {
				return nil, nil, &transformDiagnostic{Subject: item.KeyExpr.Range(), Reason: "provider requirement contains a duplicate version key"}
			}
			versionExpr = item.ValueExpr
		}
	}
	return sourceExpr, versionExpr, nil
}

func validateProviderVersionsReplacement(original *parsedFile, candidate []byte, constraints map[string]string) *transformDiagnostic {
	root, ok := original.body.(*hclsyntax.Body)
	if !ok {
		return &transformDiagnostic{Reason: "unsupported provider version replacement body syntax"}
	}
	failure := &transformDiagnostic{Subject: root.Range(), Reason: "provider version replacement changed non-target bytes or configured value"}
	validated, diagnostics := parseHCLSource(root.Range().Filename, candidate)
	if diagnostics.HasErrors() {
		return failure
	}
	if _, ok := validated.body.(*hclsyntax.Body); !ok {
		return failure
	}
	edits, _, _ := providerVersionEdits(original, constraints)
	expected := applySourceEdits(original.source, edits)
	if !bytes.Equal(candidate, expected) {
		return failure
	}
	return nil
}

type providerVersionLocation struct {
	terraformBlock         int
	requiredProvidersBlock int
	providerName           string
}

func providerVersionExpressionRanges(root *hclsyntax.Body) map[providerVersionLocation]hcl.Range {
	ranges := make(map[providerVersionLocation]hcl.Range)
	for terraformIndex, terraformBlock := range root.Blocks {
		if terraformBlock.Type != "terraform" {
			continue
		}
		for requiredIndex, requiredProviders := range terraformBlock.Body.Blocks {
			if requiredProviders.Type != "required_providers" {
				continue
			}
			for _, element := range syntaxElements(requiredProviders.Body) {
				provider := element.attribute
				if provider == nil {
					continue
				}
				_, versionExpr, diagnostic := requiredProviderVersionExpressions(provider.Expr)
				if diagnostic != nil || versionExpr == nil {
					continue
				}
				location := providerVersionLocation{
					terraformBlock:         terraformIndex,
					requiredProvidersBlock: requiredIndex,
					providerName:           provider.Name,
				}
				ranges[location] = versionExpr.Range()
			}
		}
	}
	return ranges
}

func providerRequirementExpressionRanges(root *hclsyntax.Body) map[providerVersionLocation]hcl.Range {
	ranges := make(map[providerVersionLocation]hcl.Range)
	for terraformIndex, terraformBlock := range root.Blocks {
		if terraformBlock.Type != "terraform" {
			continue
		}
		for requiredIndex, requiredProviders := range terraformBlock.Body.Blocks {
			if requiredProviders.Type != "required_providers" {
				continue
			}
			for _, element := range syntaxElements(requiredProviders.Body) {
				provider := element.attribute
				if provider == nil {
					continue
				}
				location := providerVersionLocation{
					terraformBlock:         terraformIndex,
					requiredProvidersBlock: requiredIndex,
					providerName:           provider.Name,
				}
				ranges[location] = provider.Expr.Range()
			}
		}
	}
	return ranges
}

func mapProviderVersionPositions(original, current *hclsyntax.Body, changes []transformChange, diagnostics []transformDiagnostic) {
	originalRanges := providerVersionExpressionRanges(original)
	currentRanges := providerVersionExpressionRanges(current)
	currentToOriginal := make(map[int]hcl.Range, len(currentRanges))
	for location, currentRange := range currentRanges {
		if originalRange, ok := originalRanges[location]; ok {
			currentToOriginal[currentRange.Start.Byte] = originalRange
		}
	}
	for index := range changes {
		if changes[index].Rule != "terraform/replace-provider-version" {
			continue
		}
		if originalRange, ok := currentToOriginal[changes[index].Subject.Start.Byte]; ok {
			changes[index].Subject = originalRange
		}
	}
	originalRequirements := providerRequirementExpressionRanges(original)
	currentRequirements := providerRequirementExpressionRanges(current)
	for index := range diagnostics {
		position := diagnostics[index].Subject.Start.Byte
		if originalRange, ok := currentToOriginal[position]; ok {
			diagnostics[index].Subject = originalRange
			continue
		}
		for location, currentRange := range currentRequirements {
			if position >= currentRange.Start.Byte && position < currentRange.End.Byte {
				if originalRange, ok := originalRequirements[location]; ok {
					diagnostics[index].Subject = originalRange
				}
				break
			}
		}
	}
}
