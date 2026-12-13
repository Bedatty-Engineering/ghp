package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const version = "dev"

type app struct {
	ghPath string
	host   string
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader
	env    []string
}

type account struct {
	name   string
	active bool
}

func main() {
	a := &app{host: os.Getenv("GH_HOST"), stdout: os.Stdout, stderr: os.Stderr, stdin: os.Stdin, env: os.Environ()}
	if a.host == "" {
		a.host = "github.com"
	}
	if err := a.run(os.Args[1:]); err != nil {
		fmt.Fprintf(a.stderr, "ghp: %v\n", err)
		os.Exit(1)
	}
}

func (a *app) run(args []string) error {
	command, rest := "select", args
	if len(args) > 0 {
		command, rest = args[0], args[1:]
	}
	switch command {
	case "help", "-h", "--help":
		usage(a.stdout)
		return nil
	case "version", "--version":
		_, err := fmt.Fprintf(a.stdout, "ghp %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return err
	case "install":
		return a.install(rest)
	case "agent":
		if len(rest) == 0 {
			return errors.New("usage: ghp agent setup|remove [--codex] [--claude] [--dry-run]")
		}
		switch rest[0] {
		case "setup":
			return setupAgentClients(rest[1:])
		case "remove":
			return removeAgentClients(rest[1:])
		default:
			return errors.New("usage: ghp agent setup|remove [--codex] [--claude] [--dry-run]")
		}
	}
	path, err := exec.LookPath("gh")
	if err != nil {
		return errors.New("GitHub CLI (gh) was not found in PATH; install gh before using ghp")
	}
	a.ghPath = path

	switch command {
	case "select", "":
		user, cancelled, err := a.selectAccount()
		if err != nil || cancelled {
			return err
		}
		return a.use(user)
	case "use":
		if len(rest) == 0 || strings.TrimSpace(rest[0]) == "" {
			return errors.New("usage: ghp use <account>")
		}
		return a.use(strings.TrimSpace(rest[0]))
	case "list":
		accounts, err := a.accounts()
		if err != nil {
			return err
		}
		for _, user := range accounts {
			if _, err := fmt.Fprintln(a.stdout, user.name); err != nil {
				return err
			}
		}
		return nil
	case "status":
		return a.status()
	case "mcp":
		return a.serveMCP(rest)
	case "login":
		return a.terminal("auth", "login", "--hostname", a.host)
	case "logout":
		user := ""
		if len(rest) > 0 {
			user = strings.TrimSpace(rest[0])
		} else if active, err := a.activeAccount(); err == nil {
			user = active
		}
		if user == "" {
			return fmt.Errorf("usage: ghp logout <account> (or log in to an account on %s first)", a.host)
		}
		return a.terminal("auth", "logout", "--hostname", a.host, "--user", user)
	case "signing-key":
		user := ""
		if len(rest) > 0 {
			user = strings.TrimSpace(rest[0])
		} else {
			user, _ = a.activeAccount()
		}
		return a.signingKey(user)
	default:
		return fmt.Errorf("unknown command: %s (try: ghp help)", command)
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `ghp — GitHub CLI account manager

Usage:
  ghp                              Open the interactive account menu (needs fzf)
  ghp use <account>                Switch to an authenticated account
  ghp list                         List authenticated accounts
  ghp status                       Show the active account and authentication status
  ghp login                        Authenticate another account
  ghp logout [account]             Log out an account (defaults to the active account)
  ghp signing-key [account]        Create or reuse an SSH signing key
  ghp install [directory]          Install this binary (default: ~/.local/bin)
  ghp mcp [--allow-switch]         Start the MCP server (account switching is opt-in)
  ghp agent setup [options]        Register the read-only MCP globally for Codex/Claude
  ghp agent remove [options]       Remove the MCP and managed global instructions
  ghp help

Set GH_HOST to use GitHub Enterprise instead of github.com.
Requires GitHub CLI (gh). The interactive picker also requires fzf.
`)
}

func (a *app) gh(args ...string) ([]byte, error) {
	cmd := exec.Command(a.ghPath, args...)
	cmd.Env = a.env
	return cmd.CombinedOutput()
}

func (a *app) terminal(args ...string) error {
	cmd := exec.Command(a.ghPath, args...)
	cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = a.env, a.stdin, a.stdout, a.stderr
	return cmd.Run()
}

func parseAccounts(output string) []account {
	var result []account
	var current *account
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "Logged in to ") && strings.Contains(trimmed, " account ") {
			if current != nil {
				result = append(result, *current)
			}
			part := strings.SplitN(trimmed, " account ", 2)[1]
			name := strings.Fields(part)[0]
			name = strings.TrimSuffix(name, ",")
			current = &account{name: name}
			continue
		}
		if current != nil && strings.Contains(trimmed, "Active account: true") {
			current.active = true
		}
	}
	if current != nil {
		result = append(result, *current)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].name < result[j].name })
	return result
}

func (a *app) accounts() ([]account, error) {
	out, err := a.gh("auth", "status", "--hostname", a.host)
	accounts := parseAccounts(string(out))
	if len(accounts) == 0 {
		if err != nil {
			return nil, fmt.Errorf("no authenticated accounts found for %s", a.host)
		}
		return nil, fmt.Errorf("no authenticated accounts found for %s", a.host)
	}
	return accounts, nil
}

func (a *app) activeAccount() (string, error) {
	accounts, err := a.accounts()
	if err != nil {
		return "", err
	}
	for _, user := range accounts {
		if user.active {
			return user.name, nil
		}
	}
	return "", errors.New("there is no active account")
}

func (a *app) selectAccount() (string, bool, error) {
	accounts, err := a.accounts()
	if err != nil {
		return "", false, err
	}
	fzf, err := exec.LookPath("fzf")
	if err != nil {
		return "", false, errors.New("fzf was not found; install fzf or use: ghp use <account>")
	}
	names := make([]string, 0, len(accounts))
	for _, user := range accounts {
		names = append(names, user.name)
	}
	cmd := exec.Command(fzf,
		"--prompt=  ", "--header=Select GitHub account on "+a.host, "--header-first",
		"--layout=reverse", "--height=~40%", "--min-height=8", "--border=rounded",
		"--border-label= ghp ", "--pointer=>",
		"--color=header:cyan:bold,border:cyan,label:cyan:bold,pointer:cyan:bold,prompt:cyan",
	)
	cmd.Stdin = strings.NewReader(strings.Join(names, "\n") + "\n")
	cmd.Stderr = a.stderr
	var selected bytes.Buffer
	cmd.Stdout = &selected
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 130 {
			return "", true, nil
		}
		return "", true, nil
	}
	user := strings.TrimSpace(selected.String())
	if user == "" {
		return "", true, nil
	}
	return user, false, nil
}

func (a *app) use(user string) error {
	accounts, err := a.accounts()
	if err != nil {
		return err
	}
	found := false
	for _, candidate := range accounts {
		if candidate.name == user {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("account not found on %s: %s", a.host, user)
	}
	if output, err := a.gh("auth", "switch", "--hostname", a.host, "--user", user); err != nil {
		return fmt.Errorf("switch to %s: %s", user, strings.TrimSpace(string(output)))
	}
	if _, err := fmt.Fprintf(a.stdout, "Current account (%s): %s\n", a.host, user); err != nil {
		return err
	}
	out, err := a.gh("auth", "status", "--hostname", a.host)
	if len(out) > 0 {
		_, _ = a.stdout.Write(out)
	}
	return err
}

func (a *app) status() error {
	user, err := a.activeAccount()
	if err != nil {
		fmt.Fprintf(a.stdout, "Current account (%s): none logged in.\n", a.host)
		out, statusErr := a.gh("auth", "status", "--hostname", a.host)
		if len(out) > 0 {
			_, _ = a.stdout.Write(out)
		}
		if statusErr != nil {
			return nil
		}
		return err
	}
	fmt.Fprintf(a.stdout, "Current account (%s): %s\n", a.host, user)
	out, statusErr := a.gh("auth", "status", "--hostname", a.host)
	if len(out) > 0 {
		_, _ = a.stdout.Write(out)
	}
	return statusErr
}

func (a *app) signingKey(user string) error {
	if user == "" {
		return errors.New("no active account; use: ghp signing-key <account>")
	}
	accounts, err := a.accounts()
	if err != nil {
		return err
	}
	found := false
	for _, candidate := range accounts {
		if candidate.name == user {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("account not found on %s: %s", a.host, user)
	}
	fmt.Fprint(a.stderr, "Signing key name: ")
	scanner := bufio.NewScanner(a.stdin)
	if !scanner.Scan() {
		return errors.New("could not read signing key name")
	}
	keyName := strings.TrimSpace(scanner.Text())
	if keyName == "" {
		return errors.New("signing key name cannot be empty")
	}
	token, err := a.gh("auth", "token", "--hostname", a.host, "--user", user)
	if err != nil {
		return errors.New("could not get an authentication token for the selected account")
	}
	token = bytes.TrimSpace(token)
	login, err := a.ghWithToken(token, "api", "user", "--jq", ".login")
	if err != nil {
		return errors.New("could not verify the selected GitHub account")
	}
	accountID, err := a.ghWithToken(token, "api", "user", "--jq", ".id")
	if err != nil || strings.TrimSpace(string(login)) != user || strings.TrimSpace(string(accountID)) == "" {
		return errors.New("the selected account could not be verified")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	sshDir := filepath.Join(home, ".ssh")
	hostSlug := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
			return r
		}
		return '-'
	}, a.host)
	keyPath := filepath.Join(sshDir, "gh-signing-"+hostSlug+"-"+strings.TrimSpace(string(accountID)))
	_, privateErr := os.Stat(keyPath)
	_, publicErr := os.Stat(keyPath + ".pub")
	if (privateErr == nil) != (publicErr == nil) {
		return fmt.Errorf("incomplete signing key files at %s; refusing to overwrite them", keyPath)
	}
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		return err
	}
	if privateErr == nil {
		fmt.Fprintf(a.stderr, "Reusing existing signing key at %s.\n", keyPath)
		err = a.runTool("ssh-keygen", "-c", "-C", keyName, "-P", "", "-f", keyPath)
	} else {
		err = a.runTool("ssh-keygen", "-t", "ed25519", "-C", keyName, "-f", keyPath, "-N", "")
	}
	if err != nil {
		return err
	}
	copyCommand := "cat " + shellQuote(keyPath+".pub")
	switch runtime.GOOS {
	case "darwin":
		copyCommand = "pbcopy < " + shellQuote(keyPath+".pub")
	case "windows":
		copyCommand = "Get-Content -Raw " + powershellQuote(keyPath+".pub") + " | Set-Clipboard"
	case "linux":
		if _, err := exec.LookPath("wl-copy"); err == nil {
			copyCommand = "wl-copy < " + shellQuote(keyPath+".pub")
		} else if _, err := exec.LookPath("xclip"); err == nil {
			copyCommand = "xclip -selection clipboard < " + shellQuote(keyPath+".pub")
		}
	}
	fmt.Fprintf(a.stdout, "\nSIGNING KEY SETUP\n=================\nGitHub account  : %s\nKey title       : %s\nKey directory   : %s\nPrivate key file: %s\nPublic key file : %s\n\nCopy the public key with:\n  %s\n\nAdd it at https://%s/settings/keys and choose Signing Key. Keep the private key private.\n", strings.TrimSpace(string(login)), keyName, sshDir, keyPath, keyPath+".pub", copyCommand, a.host)
	return nil
}

func (a *app) ghWithToken(token []byte, args ...string) ([]byte, error) {
	cmd := exec.Command(a.ghPath, args...)
	cmd.Env = setEnv(a.env, "GH_HOST", a.host)
	cmd.Env = setEnv(cmd.Env, "GH_TOKEN", string(token))
	return cmd.CombinedOutput()
}

func (a *app) runTool(name string, args ...string) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("%s was not found in PATH", name)
	}
	cmd := exec.Command(path, args...)
	cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = a.env, a.stdin, a.stdout, a.stderr
	return cmd.Run()
}

func (a *app) install(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	directory := filepath.Join(home, ".local", "bin")
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		directory = args[0]
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(executable)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	name := "ghp"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	destination := filepath.Join(directory, name)
	if err := os.WriteFile(destination, data, 0755); err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "Installed ghp to %s\n", destination)
	if !pathContains(os.Getenv("PATH"), directory) {
		fmt.Fprintf(a.stdout, "Add this directory to PATH: %s\n", directory)
	}
	return nil
}

func pathContains(pathValue, directory string) bool {
	for _, item := range filepath.SplitList(pathValue) {
		left, err1 := filepath.Abs(item)
		right, err2 := filepath.Abs(directory)
		if err1 == nil && err2 == nil && strings.EqualFold(filepath.Clean(left), filepath.Clean(right)) {
			return true
		}
	}
	return false
}

func setEnv(env []string, name, value string) []string {
	prefix := name + "="
	result := make([]string, 0, len(env)+1)
	for _, item := range env {
		if !strings.HasPrefix(item, prefix) {
			result = append(result, item)
		}
	}
	return append(result, prefix+value)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func powershellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
