package app

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const usage = "Usage: tfstylus <command> [flags]\n\nCommands:\n  init               Create a configuration with all rules disabled\n  plan               Show planned changes and a unified diff without modifying files\n  apply              Apply style fixes\n  version            Show version\n\nFlags:\n  -c, --config PATH  Configuration file path (init: output path)\n  --chdir DIR        Set the target directory (default: current directory)\n  -r, --recursive    Search directories recursively (plan/apply)\n  -d, --diff         Show a unified diff after applying changes (apply only)\n  --no-color         Disable color output\n  -v, --verbose...  Use verbose output (-v: info, -vv: debug, -vvv: trace)\n  -h, --help         Show this help"

var subcommandUsages = map[string]string{
	"init":    "Usage: tfstylus init [flags]\n\nCreate a configuration with all rules disabled.\n\nFlags:\n  -c, --config PATH  Output configuration file path\n  --chdir DIR        Set the target directory (default: current directory)\n  --no-color         Disable color output\n  -v, --verbose...   Use verbose output (-v: info, -vv: debug, -vvv: trace)\n  -h, --help         Show this help",
	"plan":    "Usage: tfstylus plan [flags]\n\nShow planned changes and a unified diff without modifying files.\n\nFlags:\n  -c, --config PATH  Configuration file path\n  --chdir DIR        Set the target directory (default: current directory)\n  -r, --recursive    Search directories recursively\n  --no-color         Disable color output\n  -v, --verbose...   Use verbose output (-v: info, -vv: debug, -vvv: trace)\n  -h, --help         Show this help",
	"apply":   "Usage: tfstylus apply [flags]\n\nApply style fixes.\n\nFlags:\n  -c, --config PATH  Configuration file path\n  --chdir DIR        Set the target directory (default: current directory)\n  -r, --recursive    Search directories recursively\n  -d, --diff         Show a unified diff after applying changes\n  --no-color         Disable color output\n  -v, --verbose...   Use verbose output (-v: info, -vv: debug, -vvv: trace)\n  -h, --help         Show this help",
	"version": "Usage: tfstylus version [flags]\n\nShow version.\n\nFlags:\n  --no-color         Disable color output\n  -v, --verbose...   Use verbose output (-v: info, -vv: debug, -vvv: trace)\n  -h, --help         Show this help",
}

type options struct {
	verbosity  int
	command    string
	configPath string
	directory  string
	recursive  bool
	diff       bool
	noColor    bool
	help       bool
}

type logFunc func(level int, label, format string, values ...any)

func Run(args []string, output io.Writer) error {
	return RunWithVersion(args, output, "dev")
}

func RunWithVersion(args []string, output io.Writer, version string) error {
	return RunWithWriters(args, output, io.Discard, version)
}

// RunWithWriters keeps command output separate from diagnostic logs.
func RunWithWriters(args []string, output, diagnostics io.Writer, version string) (result error) {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}

	diagColor := newColorizer(diagnostics, opts.noColor)
	outColor := newColorizer(output, opts.noColor)
	log := func(level int, label, format string, values ...any) {
		if opts.verbosity >= level {
			_, _ = fmt.Fprintln(diagnostics, diagColor.logLine(label, fmt.Sprintf(format, values...)))
		}
	}
	if opts.command != "" && !opts.help {
		log(1, "INFO", "starting %s", opts.command)
		defer func() {
			status := "completed"
			if result != nil {
				status = "finished with a nonzero status"
			}
			log(1, "INFO", "%s %s", opts.command, status)
		}()
	}

	if opts.help {
		text := usage
		if commandUsage, ok := subcommandUsages[opts.command]; ok {
			text = commandUsage
		}
		_, err = fmt.Fprintln(output, text)
		return err
	}

	if opts.command != "" {
		switch opts.command {
		case "version":
			_, err = fmt.Fprintln(output, "Version:", version)
			return err
		case "init":
			if err := runInit(opts, output); err != nil {
				return withExitCode(2, err)
			}
			return nil
		case "plan", "apply":
			return runPlanOrApply(opts, output, outColor, log)
		default:
			return fmt.Errorf("unknown command: %s", opts.command)
		}
	}

	_, err = fmt.Fprintf(output, "Version: %s\n%s\n", version, usage)
	return err
}

func runPlanOrApply(opts options, output io.Writer, outColor colorizer, log logFunc) error {
	log(3, "TRACE", "discovering targets in %q (recursive=%t)", opts.directory, opts.recursive)
	targets, err := discoverTargetFiles(opts.directory, opts.recursive)
	if err != nil {
		return withExitCode(2, err)
	}
	fileCount := 0
	for _, target := range targets {
		fileCount += len(target.files)
	}
	log(1, "INFO", "found %d directories and %d files", len(targets), fileCount)
	configs := make([]Config, len(targets))
	for index, target := range targets {
		config := Config{
			OrderAction:            true,
			OrderBackend:           true,
			OrderCheck:             true,
			OrderCloud:             true,
			OrderCloudWorkspaces:   true,
			OrderData:              true,
			OrderEphemeral:         true,
			OrderImport:            true,
			OrderList:              true,
			OrderModule:            true,
			OrderMoved:             true,
			OrderOutput:            true,
			OrderProvider:          true,
			OrderRemoved:           true,
			OrderRequiredProviders: true,
			OrderRequiredVersion:   true,
			OrderResource:          true,
			OrderVariable:          true,
			RenameLocalsFile:       true,
			RenameOutputsFile:      true,
			RenameTerraformFile:    true,
			RenameVariablesFile:    true,
		}
		log(3, "TRACE", "resolving configuration for %q", target.directory)
		for _, file := range target.files {
			log(2, "DEBUG", "target %q", file)
		}
		configPath := opts.configPath
		if configPath == "" {
			configPath, err = discoverConfig(target.directory)
			if err != nil {
				return withExitCode(2, err)
			}
		}
		if configPath != "" {
			log(2, "DEBUG", "configuration %q", configPath)
			config, err = loadConfig(configPath)
			if err != nil {
				return withExitCode(2, err)
			}
		}
		if configPath == "" {
			log(2, "DEBUG", "using default configuration for %q", target.directory)
		}
		configs[index] = config
	}
	log(3, "TRACE", "preparing and validating %s candidates", opts.command)
	if opts.command == "plan" {
		return runPlan(targets, configs, opts.directory, output, outColor)
	}
	return applyTargets(targets, configs, opts.directory, opts.diff, output, outColor)
}

func parseArgs(args []string) (options, error) {
	opts := options{directory: "."}
	chdirSet := false
	var parseErr error
	recordErr := func(err error) {
		if parseErr == nil {
			parseErr = err
		}
	}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		flag, value, hasValue := strings.Cut(argument, "=")
		switch flag {
		case "-h", "--help":
			opts.help = true
		case "-c", "--config", "--chdir":
			if flag == "--chdir" && chdirSet {
				recordErr(errors.New("chdir may only be specified once"))
				continue
			}
			if flag != "--chdir" && opts.configPath != "" {
				recordErr(errors.New("config may only be specified once"))
				continue
			}
			value, consumed, err := parseOptionValue(argument, args[index+1:])
			if err != nil {
				recordErr(err)
				continue
			}
			index += consumed
			if flag == "--chdir" {
				opts.directory, chdirSet = value, true
			} else {
				opts.configPath = value
			}
		case "-r", "--recursive":
			opts.recursive = true
			if hasValue {
				recursive, err := strconv.ParseBool(value)
				if err != nil {
					recordErr(fmt.Errorf("invalid value for %s: %q", flag, value))
					continue
				}
				opts.recursive = recursive
			}
		case "-v", "--verbose":
			if hasValue {
				recordErr(fmt.Errorf("%s does not accept a value", flag))
				continue
			}
			if opts.verbosity < 3 {
				opts.verbosity++
			}
		case "-d", "--diff":
			if hasValue {
				recordErr(fmt.Errorf("%s does not accept a value", flag))
				continue
			}
			opts.diff = true
		case "--no-color":
			if hasValue {
				recordErr(fmt.Errorf("%s does not accept a value", flag))
				continue
			}
			opts.noColor = true
		default:
			if strings.HasPrefix(argument, "-v") && strings.TrimLeft(argument[1:], "v") == "" {
				opts.verbosity += len(argument) - 1
				if opts.verbosity > 3 {
					opts.verbosity = 3
				}
				continue
			}
			if strings.HasPrefix(argument, "-") {
				recordErr(fmt.Errorf("unknown option: %s", argument))
				continue
			}
			if opts.command != "" {
				recordErr(fmt.Errorf("unexpected argument: %s", argument))
				continue
			}
			opts.command = argument
		}
	}
	if opts.help {
		return opts, nil
	}
	if parseErr != nil {
		return options{}, parseErr
	}
	if opts.diff && opts.command != "apply" {
		return options{}, errors.New("--diff is only supported by the apply command")
	}
	return opts, nil
}

func parseOptionValue(argument string, remaining []string) (value string, consumed int, err error) {
	flag, value, hasValue := strings.Cut(argument, "=")
	if !hasValue {
		if len(remaining) == 0 {
			return "", 0, fmt.Errorf("missing value for %s", flag)
		}
		value = remaining[0]
		consumed = 1
	}
	if value == "" || strings.HasPrefix(value, "-") {
		return "", 0, fmt.Errorf("missing value for %s", flag)
	}
	return value, consumed, nil
}
