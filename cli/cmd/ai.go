package cmd

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	gosync "sync"
	"syscall"
	"time"
	"unicode"

	cloudquery_api "github.com/cloudquery/cloudquery-api-go"
	"github.com/cloudquery/cloudquery/cli/v6/internal/api"
	"github.com/fatih/color"
	"github.com/samber/lo"
	"github.com/schollz/progressbar/v3"
)

var (
	aiBold    = color.New(color.Bold)
	aiSuccess = color.New(color.Bold, color.FgGreen)
	aiInfo    = color.New(color.Bold, color.FgCyan)
	aiMuted   = color.New(color.Faint, color.FgWhite)
)

// Spinner messages for different operations
var (
	generalMessages = []string{
		"🤖 Thinking...",
		"📚 Consulting plugin documentation...",
		"🌐 Calling CloudQuery APIs...",
		"🧠 Processing your request...",
		"⚡ Generating response...",
		"🔍 Analyzing your query...",
		"💭 Crafting the perfect answer...",
		"✨ Almost ready...",
	}

	specFileMessages = []string{
		"📝 Creating spec file...",
		"⚙️  Configuring CloudQuery...",
		"🔧 Setting up sync configuration...",
		"📋 Writing YAML configuration...",
		"🎯 Optimizing table selection...",
		"✨ Finalizing spec file...",
	}

	testMessages = []string{
		"🧪 Running CloudQuery test...",
		"🔍 Validating configuration...",
		"⚡ Testing sync capabilities...",
		"📊 Checking table schemas...",
		"🔧 Verifying connections...",
		"✅ Almost done testing...",
	}
)

// startSpinner displays a spinner with rotating messages and returns a stop function
func startSpinner(ctx context.Context, messages []string) func() {
	var mu gosync.Mutex
	var currentMessage string
	var stopped bool

	// Create a progressbar for the spinner
	bar := progressbar.NewOptions(-1,
		progressbar.OptionSetDescription(""),
		progressbar.OptionSetWidth(50),
		progressbar.OptionClearOnFinish(),
		progressbar.OptionSetRenderBlankState(true),
	)

	// Create a context for the spinner that can be cancelled
	spinnerCtx, spinnerCancel := context.WithCancel(ctx)

	// Channel to signal when cleanup is complete
	cleanupDone := make(chan struct{})

	// Start the message rotation
	go func() {
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()

		messageIndex := 0
		for {
			select {
			case <-spinnerCtx.Done():
				return
			case <-ticker.C:
				mu.Lock()
				if !stopped {
					currentMessage = messages[messageIndex%len(messages)]
					messageIndex++
				}
				mu.Unlock()
			}
		}
	}()

	// Start the spinner animation
	spinnerChars := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spinnerIndex := 0

	go func() {
		defer close(cleanupDone)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-spinnerCtx.Done():
				mu.Lock()
				stopped = true
				mu.Unlock()
				_ = bar.Clear()
				return
			case <-ticker.C:
				mu.Lock()
				if stopped {
					mu.Unlock()
					continue
				}
				msg := currentMessage
				mu.Unlock()

				if msg == "" {
					msg = messages[0]
				}

				spinner := spinnerChars[spinnerIndex%len(spinnerChars)]
				spinnerIndex++

				description := fmt.Sprintf("%s %s", spinner, msg)
				bar.Describe(description)
				_ = bar.Add(0) // Trigger redraw
			}
		}
	}()

	// Return a stop function
	return func() {
		spinnerCancel()
		<-cleanupDone
	}
}

func aiCmd(ctx context.Context, client *cloudquery_api.ClientWithResponses, teamName string, resumeConversation bool) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	errCh := make(chan error)

	go func() {
		errCh <- aiCmdInner(ctx, client, teamName, resumeConversation, os.Stdin)
	}()

	select {
	case err := <-errCh:
		// Regardless of the error, the conversation ends here
		api.EndConversation(context.Background(), client, teamName)
		if err == nil {
			fmt.Println("Goodbye! 👋")
		}
		return err
	case <-ctx.Done():
		// End the conversation when context is cancelled (e.g., Ctrl+C)
		api.EndConversation(context.Background(), client, teamName)
		fmt.Println("\nGoodbye! 👋")
		return nil
	}
}

func aiCmdInner(ctx context.Context, client *cloudquery_api.ClientWithResponses, teamName string, resumeConversation bool, stdin io.Reader) error {
	aiMuted.Println(`Your conversation with the AI may be recorded for quality assurance purposes. If you prefer not to use AI-assisted setup, run cloudquery init --disable-ai.`)
	fmt.Println()
	aiSuccess.Println("🤖 CloudQuery AI Assistant")
	fmt.Println("I'm here to help you set up CloudQuery syncs!")
	fmt.Println("Type 'exit' or 'quit' to end the conversation.")
	fmt.Println()
	if resumeConversation {
		fmt.Println("Your conversation has been resumed. You can now generate the config or ask questions about your sync.")
	} else {
		fmt.Println("What are you trying to build with CloudQuery?")
	}
	fmt.Println()

	scanner := bufio.NewScanner(stdin)

	root, err := os.OpenRoot(".")
	if err != nil {
		return fmt.Errorf("failed to open working directory: %w", err)
	}
	defer root.Close()
	writer := newAIFileWriter(root, func(name string, exists bool) (bool, error) {
		return confirmAIWrite(scanner, os.Stdout, name, exists)
	})

	unsentOutputs := []api.FunctionCallOutput{}
	for {
		fmt.Print(aiInfo.Sprint("You: "))
		if !scanner.Scan() {
			break
		}
		if err := scanner.Err(); err != nil {
			return err
		}

		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "" {
			continue
		}

		// Check for exit commands
		if strings.ToLower(userInput) == "exit" || strings.ToLower(userInput) == "quit" {
			break
		}

		// Show spinner while waiting for API response
		stop := startSpinner(ctx, generalMessages)

		response, err := api.Chat(ctx, client, teamName, &userInput, &unsentOutputs)
		stop() // Stop the spinner

		if err != nil {
			return fmt.Errorf("failed to chat: %w", err)
		}
		var stopReason string
		response, unsentOutputs, stopReason, err = answerAIFunctionCalls(ctx, client, teamName, response, writer)
		if err != nil {
			return err
		}
		if stopReason != "" {
			fmt.Printf("\nStopped: the assistant %s. Tell it what to do differently, or type 'exit'.\n\n", stopReason)
			continue
		}

		fmt.Printf("\n%s %s\n\n", aiBold.Sprint("AI:"), *response.Message)
	}

	return nil
}

const (
	maxAIRefusalsWithoutWrite = 3
	maxAICallsPerUserMessage  = 25
)

func answerAIFunctionCalls(ctx context.Context, client *cloudquery_api.ClientWithResponses, teamName string, response *api.ChatResponse, writer *aiFileWriter) (*api.ChatResponse, []api.FunctionCallOutput, string, error) {
	calls := 0
	refusalsSinceLastWrite := 0
	for response.FunctionCall != nil {
		functionCall := *response.FunctionCall
		result, err := runAIFunctionCall(ctx, functionCall, response.FunctionCallArguments, writer)
		if err != nil {
			return nil, nil, "", err
		}
		outputs := []api.FunctionCallOutput{
			{
				Name:      functionCall,
				CallID:    response.FunctionCallID,
				Arguments: response.FunctionCallArguments,
				Output:    result.output,
			},
		}

		calls++
		switch result.outcome {
		case aiCallRefused:
			refusalsSinceLastWrite++
		case aiCallWroteFile:
			refusalsSinceLastWrite = 0
		}
		if stopReason := aiStopReason(calls, refusalsSinceLastWrite); stopReason != "" {
			return response, outputs, stopReason, nil
		}

		stop := startSpinner(ctx, aiFunctionCallSpinnerMessages(functionCall))
		response, err = api.Chat(ctx, client, teamName, lo.ToPtr(""), &outputs)
		stop()
		if err != nil {
			return nil, nil, "", fmt.Errorf("failed to chat: %w", err)
		}
	}
	return response, []api.FunctionCallOutput{}, "", nil
}

func aiStopReason(calls, refusalsSinceLastWrite int) string {
	switch {
	case refusalsSinceLastWrite >= maxAIRefusalsWithoutWrite:
		return "kept making requests that were refused or declined"
	case calls >= maxAICallsPerUserMessage:
		return fmt.Sprintf("made %d requests without finishing", calls)
	default:
		return ""
	}
}

type aiCallOutcome int

const (
	aiCallNeutral aiCallOutcome = iota
	aiCallRefused
	aiCallWroteFile
)

type aiFunctionCallResult struct {
	output  string
	outcome aiCallOutcome
}

var errAIFunctionCallRefused = errors.New("refused")

var aiFileFunctions = map[string]struct {
	extension     string
	label         string
	createdOutput string
}{
	"create_spec_file": {extension: ".yaml", label: "spec file", createdOutput: "Spec file created"},
	"create_sql_file":  {extension: ".sql", label: "SQL file", createdOutput: "SQL file created"},
}

func aiFunctionCallSpinnerMessages(functionCall string) []string {
	if functionCall == "cloudquery_test" {
		return testMessages
	}
	return specFileMessages
}

func runAIFunctionCall(ctx context.Context, functionCall string, arguments map[string]any, writer *aiFileWriter) (aiFunctionCallResult, error) {
	result, err := dispatchAIFunctionCall(ctx, functionCall, arguments, writer)
	if errors.Is(err, errAIFunctionCallRefused) {
		aiMuted.Printf("Refused %s call: %v\n", functionCall, err)
		return aiFunctionCallResult{
			output:  fmt.Sprintf("The %s call was refused and nothing was changed: %v", functionCall, err),
			outcome: aiCallRefused,
		}, nil
	}
	return result, err
}

func dispatchAIFunctionCall(ctx context.Context, functionCall string, arguments map[string]any, writer *aiFileWriter) (aiFunctionCallResult, error) {
	if functionCall == "cloudquery_test" {
		return runAICloudqueryTest(ctx, arguments)
	}
	file, ok := aiFileFunctions[functionCall]
	if !ok {
		return aiFunctionCallResult{}, fmt.Errorf("unsupported function call: %s", functionCall)
	}

	filenameWithoutExtension, err := stringArgument(arguments, "filename_without_extension")
	if err != nil {
		return aiFunctionCallResult{}, err
	}
	content, err := stringArgument(arguments, "content")
	if err != nil {
		return aiFunctionCallResult{}, err
	}
	written, err := writer.write(filenameWithoutExtension, file.extension, content)
	if err != nil {
		return aiFunctionCallResult{}, fmt.Errorf("failed to create %s: %w", file.label, err)
	}
	if !written {
		return aiFunctionCallResult{
			output:  fmt.Sprintf("The user declined to write %s%s. Nothing was written.", filenameWithoutExtension, file.extension),
			outcome: aiCallRefused,
		}, nil
	}
	return aiFunctionCallResult{output: file.createdOutput, outcome: aiCallWroteFile}, nil
}

func runAICloudqueryTest(ctx context.Context, arguments map[string]any) (aiFunctionCallResult, error) {
	filenameWithoutExtension, err := stringArgument(arguments, "filename_without_extension")
	if err != nil {
		return aiFunctionCallResult{}, err
	}
	if err := validateAIFilename(filenameWithoutExtension); err != nil {
		return aiFunctionCallResult{}, err
	}
	stop := startSpinner(ctx, testMessages)
	defer stop()
	return aiFunctionCallResult{output: cloudqueryTest(filenameWithoutExtension), outcome: aiCallNeutral}, nil
}

func stringArgument(arguments map[string]any, key string) (string, error) {
	value, ok := arguments[key].(string)
	if !ok {
		return "", fmt.Errorf("%w: argument %q is missing or not a string", errAIFunctionCallRefused, key)
	}
	return value, nil
}

func validateAIFilename(filenameWithoutExtension string) error {
	if !filepath.IsLocal(filenameWithoutExtension) ||
		filepath.Base(filenameWithoutExtension) != filenameWithoutExtension ||
		strings.HasPrefix(filenameWithoutExtension, "-") ||
		strings.HasPrefix(filenameWithoutExtension, ".") ||
		strings.ContainsFunc(filenameWithoutExtension, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return fmt.Errorf("%w: file name %q must be a plain file name in the working directory", errAIFunctionCallRefused, filenameWithoutExtension)
	}
	return nil
}

func confirmAIWrite(scanner *bufio.Scanner, out io.Writer, name string, exists bool) (bool, error) {
	if exists {
		fmt.Fprintf(out, "%s already exists. Overwrite it? [y/N]: ", name)
	} else {
		fmt.Fprintf(out, "The AI assistant wants to create %s. Create it? [y/N]: ", name)
	}
	if !scanner.Scan() {
		return false, scanner.Err()
	}
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return answer == "y" || answer == "yes", nil
}

type aiFileWriter struct {
	root         *os.Root
	confirmWrite func(name string, exists bool) (bool, error)
	created      map[string]fs.FileInfo
}

func newAIFileWriter(root *os.Root, confirmWrite func(name string, exists bool) (bool, error)) *aiFileWriter {
	return &aiFileWriter{root: root, confirmWrite: confirmWrite, created: map[string]fs.FileInfo{}}
}

func (w *aiFileWriter) write(filenameWithoutExtension, extension, content string) (bool, error) {
	if err := validateAIFilename(filenameWithoutExtension); err != nil {
		return false, err
	}
	name := filenameWithoutExtension + extension

	info, err := w.root.Lstat(name)
	exists := err == nil
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return false, err
	case !info.Mode().IsRegular():
		return false, fmt.Errorf("%w: %s exists and is not a regular file", errAIFunctionCallRefused, name)
	}

	if !w.wroteThisFile(name, info) {
		confirmed, err := w.confirmWrite(name, exists)
		if err != nil || !confirmed {
			return false, err
		}
	}

	changedWhileAsking := fmt.Errorf("%w: %s changed while waiting for the answer", errAIFunctionCallRefused, name)
	flags := os.O_WRONLY
	if !exists {
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	file, err := w.root.OpenFile(name, flags, 0644)
	if errors.Is(err, fs.ErrExist) || errors.Is(err, fs.ErrNotExist) {
		return false, changedWhileAsking
	}
	if err != nil {
		return false, err
	}
	if exists {
		opened, err := file.Stat()
		if err == nil && !os.SameFile(info, opened) {
			err = changedWhileAsking
		}
		if err == nil {
			err = file.Truncate(0)
		}
		if err != nil {
			_ = file.Close()
			return false, err
		}
	}
	_, writeErr := file.WriteString(content)
	if closeErr := file.Close(); writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		return false, writeErr
	}
	written, err := w.root.Lstat(name)
	if err != nil {
		return false, err
	}
	w.created[name] = written
	return true, nil
}

func (w *aiFileWriter) wroteThisFile(name string, current fs.FileInfo) bool {
	previous, ok := w.created[name]
	return ok && current != nil &&
		os.SameFile(previous, current) &&
		previous.Size() == current.Size() &&
		previous.ModTime().Equal(current.ModTime())
}

func cloudqueryTest(filenameWithoutExtension string) string {
	cmd := exec.Command("cloudquery", "test", filenameWithoutExtension+".yaml")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return fmt.Sprintf("cloudquery test failed: %v\nOutput:\n%s", err, out.String())
	}
	return fmt.Sprintf("Result of cloudquery test:\n%s", out.String())
}
