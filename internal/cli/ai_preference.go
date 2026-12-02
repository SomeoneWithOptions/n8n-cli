package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/SomeoneWithOptions/n8n-cli/internal/config"
	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
)

const (
	aiPreferenceResource    = "aiPreference"
	maxAIPreferenceDocument = 1 << 20
	// aiPreferenceListWidth is how many characters of content a list row shows.
	aiPreferenceListWidth = 60
)

func newAIPreferenceCommand(opts Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ai-preference",
		Short: "Manage AI preferences",
		Long: "Manage the AI preferences of an n8n instance (n8n 2.50 and later).\n\n" +
			"An AI preference is one instruction, written as the user would say it,\n" +
			"that the n8n AI features follow. It belongs to one user (scope user),\n" +
			"one project (scope project), or the whole instance (scope instance).\n" +
			"Each scope holds at most 50 preferences, and two preferences in one scope\n" +
			"cannot have the same text. Start with 'list' to find the ID, then get,\n" +
			"create, update, or delete. Instances before n8n 2.50 answer 404.",
		Example: "  n8n ai-preference list --scope project --project-id PROJECT_ID\n" +
			"  n8n ai-preference create --scope user --content \"Answer in Spanish\"\n" +
			"  n8n ai-preference update PREFERENCE_ID --content \"Answer in French\"\n" +
			"  n8n ai-preference delete PREFERENCE_ID --yes",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(
		newAIPreferenceListCommand(opts),
		newAIPreferenceGetCommand(opts),
		newAIPreferenceCreateCommand(opts),
		newAIPreferenceUpdateCommand(opts),
		newAIPreferenceDeleteCommand(opts),
	)
	return cmd
}

type aiPreferenceListFlags struct {
	instance  instanceFlags
	limit     int
	cursor    string
	all       bool
	scope     string
	projectID string
	view      listViewFlags
	output    string
}

func newAIPreferenceListCommand(opts Options) *cobra.Command {
	var f aiPreferenceListFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List AI preferences",
		Long: "List the AI preferences you can read, one cursor page at a time: the\n" +
			"instance preferences, your own, and those of the projects where you hold\n" +
			"projectAiPreference:list. With the aiPreference:list permission the list\n" +
			"also has other users' preferences. Narrow it with --scope and\n" +
			"--project-id. Text shows ID, scope, owner (project or user), source, the\n" +
			"update time, and the start of the content. Requires aiPreference:list and\n" +
			"n8n 2.50 or later.\n\n" +
			scriptViewHelp("AI preference", "ID and scope") + "\n\n" +
			cursorCollectionHelp,
		Example: "  n8n ai-preference list\n" +
			"  n8n ai-preference list --scope project --project-id PROJECT_ID --all\n" +
			"  n8n ai-preference list --quiet\n" +
			"  n8n ai-preference list --limit 50 --output json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAIPreferenceList(cmd.Context(), opts, f)
		},
	}
	f.instance.register(cmd)
	cmd.Flags().StringVar(&f.scope, "scope", "", "only list preferences of this scope: user, project, or instance (default: every scope)")
	cmd.Flags().StringVar(&f.projectID, "project-id", "", "only list preferences of this project, 1 to 36 characters (default: every project)")
	cmd.Flags().IntVar(&f.limit, "limit", 0, "preferences per API page, 1 to 250 (default: server default of 100)")
	cmd.Flags().StringVar(&f.cursor, "cursor", "", "pagination cursor returned by a previous list (default: the first page)")
	cmd.Flags().BoolVar(&f.all, "all", false, "follow every page instead of one (maximum 10,000 preferences; hitting it warns and sets JSON collection.truncated)")
	f.view.register(cmd, "AI preference", "ID and scope")
	cmd.Flags().StringVar(&f.output, "output", outputText, "output format: text or json (JSON is a page object with data and nextCursor, plus collection with --all)")
	return cmd
}

func runAIPreferenceList(ctx context.Context, opts Options, f aiPreferenceListFlags) error {
	if err := f.view.validate(f.output); err != nil {
		return err
	}
	list := n8n.AIPreferenceListOptions{ListOptions: n8n.ListOptions{Limit: f.limit, Cursor: f.cursor}, Scope: f.scope, ProjectID: f.projectID}
	if err := list.Validate(); err != nil {
		return err
	}
	client, resolution, err := opts.apiClient(f.instance)
	if err != nil {
		return err
	}
	fetch := func(ctx context.Context, page n8n.ListOptions) (n8n.Page[n8n.AIPreference], error) {
		list.ListOptions = page
		return client.ListAIPreferences(ctx, list)
	}
	var page n8n.Page[n8n.AIPreference]
	var collection *listCollection
	if f.all {
		page, collection, err = collectPage(ctx, fetch, list.ListOptions)
	} else {
		page, err = fetch(ctx, list.ListOptions)
	}
	if err != nil {
		return aiPreferenceAPIError(err, resolution, "list", "")
	}
	switch {
	case f.output == outputJSON:
		err = writePageJSON(opts.Streams.Out, page, collection)
	case f.view.enabled():
		err = writeScriptPage(opts, f.view, "AI preference", page, collection, aiPreferenceListEmptyHint, func(p n8n.AIPreference) scriptListRow {
			return scriptListRow{ID: p.ID, Fields: []string{p.Scope}}
		})
	default:
		err = writeAIPreferenceListText(opts, resolution, page)
	}
	return finishCollection(opts.Streams.Err, collection, err)
}

const aiPreferenceListEmptyHint = "No AI preferences were returned. Check --scope and --project-id, or create one with 'n8n ai-preference create --scope user --content TEXT'."

func writeAIPreferenceListText(opts Options, resolution config.Resolution, page n8n.Page[n8n.AIPreference]) error {
	tw := tabwriter.NewWriter(opts.Streams.Out, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "Instance:\t%s\n", resolution.URL)
	fmt.Fprintf(tw, "AI preferences:\t%d\n", len(page.Data))
	if len(page.Data) > 0 {
		fmt.Fprintln(tw, "\nID\tSCOPE\tOWNER\tSOURCE\tUPDATED\tCONTENT")
		for _, p := range page.Data {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", p.ID, p.Scope, emptyDash(aiPreferenceOwner(p)), emptyDash(p.Source), emptyDash(p.UpdatedAt), aiPreferenceSnippet(p.Content))
		}
	}
	if page.NextCursor != "" {
		fmt.Fprintf(tw, "\nNext cursor:\t%s\n", page.NextCursor)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if len(page.Data) == 0 {
		fmt.Fprintln(opts.Streams.Err, aiPreferenceListEmptyHint)
	}
	return nil
}

// aiPreferenceOwner names the project or user a preference belongs to; an
// instance preference has neither.
func aiPreferenceOwner(p n8n.AIPreference) string {
	switch {
	case derefString(p.ProjectID) != "":
		return "project " + *p.ProjectID
	case derefString(p.UserID) != "":
		return "user " + *p.UserID
	}
	return ""
}

// aiPreferenceSnippet renders content on one line, cut to the list width.
func aiPreferenceSnippet(content string) string {
	line := strings.Join(strings.Fields(content), " ")
	if utf8.RuneCountInString(line) <= aiPreferenceListWidth {
		return line
	}
	runes := []rune(line)
	return string(runes[:aiPreferenceListWidth-3]) + "..."
}

type aiPreferenceReadFlags struct {
	instance instanceFlags
	output   string
}

func (f *aiPreferenceReadFlags) register(cmd *cobra.Command, json string) {
	f.instance.register(cmd)
	cmd.Flags().StringVar(&f.output, "output", outputText, "output format: text or json ("+json+")")
}

func newAIPreferenceGetCommand(opts Options) *cobra.Command {
	var f aiPreferenceReadFlags
	cmd := &cobra.Command{
		Use:   "get <preference-id>",
		Short: "Get one AI preference",
		Long: "Get one AI preference by ID, as listed by 'n8n ai-preference list'. Text\n" +
			"shows scope, owner, source, timestamps, and the full content; JSON is the\n" +
			"full preference. The JSON can seed 'n8n ai-preference update --input' or\n" +
			"'create --input': read-only fields (id, source, timestamps) are dropped\n" +
			"there. Read-only; requires aiPreference:read and n8n 2.50 or later.",
		Example: "  n8n ai-preference get PREFERENCE_ID\n" +
			"  n8n ai-preference get PREFERENCE_ID --output json > preference.json",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutput(f.output); err != nil {
				return err
			}
			if err := n8n.ValidateAIPreferenceID(args[0]); err != nil {
				return err
			}
			client, resolution, err := opts.apiClient(f.instance)
			if err != nil {
				return err
			}
			preference, err := client.GetAIPreference(cmd.Context(), args[0])
			if err != nil {
				return aiPreferenceAPIError(err, resolution, "read", args[0])
			}
			return writeAIPreferenceResult(opts, resolution, "AI preference", preference, f.output)
		},
	}
	f.register(cmd, "JSON is the full preference")
	return cmd
}

// aiPreferenceWriteFlags are the document flags create and update share.
type aiPreferenceWriteFlags struct {
	aiPreferenceReadFlags
	input     string
	content   string
	scope     string
	projectID string
	userID    string
	yes       bool
}

func (f *aiPreferenceWriteFlags) register(cmd *cobra.Command, json, defaults string) {
	f.aiPreferenceReadFlags.register(cmd, json)
	cmd.Flags().StringVar(&f.input, "input", "", "preference document JSON file path, or - for stdin, maximum 1 MiB; 'ai-preference get --output json' works (default: none)")
	cmd.Flags().StringVar(&f.content, "content", "", "the instruction, 1 to 2000 characters; overrides content in --input (default: "+defaults+")")
	cmd.Flags().StringVar(&f.scope, "scope", "", "user, project, or instance; overrides scope in --input (default: "+defaults+")")
	cmd.Flags().StringVar(&f.projectID, "project-id", "", "project of a project preference, at most 36 characters; empty clears it (default: "+defaults+")")
	cmd.Flags().StringVar(&f.userID, "user-id", "", "user (UUID) of a user preference; empty clears it (default: "+defaults+")")
	cmd.Flags().BoolVar(&f.yes, "yes", false, "confirm reading the document from stdin (required with --input -)")
}

// overlay applies the changed flags to request. A scope change clears the
// project and user IDs the new scope has no use for, unless their flags set
// them too.
func (f aiPreferenceWriteFlags) overlay(cmd *cobra.Command, request *n8n.AIPreferenceRequest) {
	if cmd.Flags().Changed("content") {
		request.Content = f.content
	}
	if cmd.Flags().Changed("scope") && f.scope != request.Scope {
		request.Scope = f.scope
		if f.scope != n8n.AIPreferenceScopeProject {
			request.ProjectID = nil
		}
		if f.scope != n8n.AIPreferenceScopeUser {
			request.UserID = nil
		}
	}
	if cmd.Flags().Changed("project-id") {
		request.ProjectID = nonEmptyText(f.projectID)
	}
	if cmd.Flags().Changed("user-id") {
		request.UserID = nonEmptyText(f.userID)
	}
}

// flagRequest is the request the changed flags alone describe, so their
// values can be checked before any request.
func (f aiPreferenceWriteFlags) flagRequest(cmd *cobra.Command) n8n.AIPreferenceRequest {
	var request n8n.AIPreferenceRequest
	f.overlay(cmd, &request)
	if cmd.Flags().Changed("content") && f.content == "" {
		// An empty --content is never valid; make ValidateFields see it.
		request.Content = " "
	}
	return request
}

func (f aiPreferenceWriteFlags) anyDocumentFlag(cmd *cobra.Command) bool {
	for _, name := range []string{"content", "scope", "project-id", "user-id"} {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}

func nonEmptyText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

type aiPreferenceCreateFlags struct {
	aiPreferenceWriteFlags
	idempotency idempotencyFlag
}

func newAIPreferenceCreateCommand(opts Options) *cobra.Command {
	var f aiPreferenceCreateFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an AI preference",
		Long: "Create an AI preference for yourself (--scope user), for a project\n" +
			"(--scope project with --project-id), or for the whole instance (--scope\n" +
			"instance). A preference for the instance or for another user (--user-id)\n" +
			"needs the aiPreference:create permission; one for a project needs\n" +
			"projectAiPreference:create in that project. Each scope holds at most 50\n" +
			"preferences, and two in one scope cannot have the same text.\n\n" +
			"--input accepts 'n8n ai-preference get --output json' to copy one: its\n" +
			"read-only fields (id, source, createdAt, updatedAt) are dropped and\n" +
			"reported on stderr. Flags override the --input values. --input -\n" +
			"requires --yes. Requires aiPreference:create and n8n 2.50 or later.\n\n" +
			idempotencyHelp,
		Example: "  n8n ai-preference create --scope user --content \"Answer in Spanish\"\n" +
			"  n8n ai-preference create --scope project --project-id PROJECT_ID --content \"Use snake_case node names\"\n" +
			"  n8n ai-preference get PREFERENCE_ID --output json | n8n ai-preference create --input - --scope instance --yes",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAIPreferenceCreate(cmd, opts, f)
		},
	}
	f.aiPreferenceWriteFlags.register(cmd, "JSON is the created preference", "the --input value")
	f.idempotency.register(cmd)
	return cmd
}

func runAIPreferenceCreate(cmd *cobra.Command, opts Options, f aiPreferenceCreateFlags) error {
	if err := validateOutput(f.output); err != nil {
		return err
	}
	if f.input == "-" && !f.yes {
		return fmt.Errorf("--input - consumes stdin, which cannot also answer a confirmation: pass --yes after reviewing the document")
	}
	if err := f.idempotency.validate(); err != nil {
		return err
	}
	var request n8n.AIPreferenceRequest
	if f.input != "" {
		var err error
		if request, err = readAIPreferenceDocument(opts, f.input); err != nil {
			return err
		}
	}
	f.overlay(cmd, &request)
	if err := request.Validate(); err != nil {
		return err
	}
	client, resolution, err := opts.apiClient(f.instance)
	if err != nil {
		return err
	}
	created, err := client.CreateAIPreference(cmd.Context(), request, f.idempotency.resolve(opts.Streams.Err)...)
	if err != nil {
		if refused := f.idempotency.refusal(err, resolution); refused != nil {
			return refused
		}
		return aiPreferenceAPIError(err, resolution, "create", request.Scope)
	}
	return writeAIPreferenceResult(opts, resolution, "Created", created, f.output)
}

func newAIPreferenceUpdateCommand(opts Options) *cobra.Command {
	var f aiPreferenceWriteFlags
	cmd := &cobra.Command{
		Use:   "update <preference-id>",
		Short: "Replace an AI preference",
		Long: "Replace an AI preference with a full body: content, scope, and the\n" +
			"project or user of the scope. Without --input, the current preference is\n" +
			"read first and the flags change only the fields they name; the others\n" +
			"keep their current value (reported on stderr). With --input, the document\n" +
			"is the full body ('n8n ai-preference get --output json' works; read-only\n" +
			"fields are dropped and reported on stderr), and flags override it.\n\n" +
			"A new --scope moves the preference: the project and user IDs the new\n" +
			"scope does not use are cleared. A move needs the delete permission on the\n" +
			"old scope and the create permission on the new one, and the API key also\n" +
			"needs aiPreference:create and aiPreference:delete. --input - requires\n" +
			"--yes. Requires aiPreference:update and n8n 2.50 or later.",
		Example: "  n8n ai-preference update PREFERENCE_ID --content \"Answer in French\"\n" +
			"  n8n ai-preference update PREFERENCE_ID --scope project --project-id PROJECT_ID\n" +
			"  n8n ai-preference update PREFERENCE_ID --input preference.json",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAIPreferenceUpdate(cmd, opts, args[0], f)
		},
	}
	f.register(cmd, "JSON is the updated preference", "the --input value, else the current value")
	return cmd
}

func runAIPreferenceUpdate(cmd *cobra.Command, opts Options, id string, f aiPreferenceWriteFlags) error {
	if err := validateOutput(f.output); err != nil {
		return err
	}
	if err := n8n.ValidateAIPreferenceID(id); err != nil {
		return err
	}
	if f.input == "-" && !f.yes {
		return fmt.Errorf("--input - consumes stdin, which cannot also answer a confirmation: pass --yes after reviewing the document")
	}
	if f.input == "" && !f.anyDocumentFlag(cmd) {
		return fmt.Errorf("nothing to update: pass --content, --scope, --project-id, --user-id, or --input with the full preference")
	}
	if err := f.flagRequest(cmd).ValidateFields(); err != nil {
		return err
	}
	var request n8n.AIPreferenceRequest
	if f.input != "" {
		var err error
		if request, err = readAIPreferenceDocument(opts, f.input); err != nil {
			return err
		}
		f.overlay(cmd, &request)
		if err := request.Validate(); err != nil {
			return err
		}
	}
	client, resolution, err := opts.apiClient(f.instance)
	if err != nil {
		return err
	}
	if f.input == "" {
		current, err := client.GetAIPreference(cmd.Context(), id)
		if err != nil {
			return aiPreferenceAPIError(err, resolution, "read", id)
		}
		request = current.Request()
		f.overlay(cmd, &request)
		if err := request.Validate(); err != nil {
			return err
		}
		fmt.Fprintf(opts.Streams.Err, "Fields without a flag keep the current value of AI preference %s.\n", id)
	}
	updated, err := client.UpdateAIPreference(cmd.Context(), id, request)
	if err != nil {
		return aiPreferenceAPIError(err, resolution, "update", id)
	}
	return writeAIPreferenceResult(opts, resolution, "Updated", updated, f.output)
}

// readAIPreferenceDocument decodes a create or update document strictly after
// dropping the read-only fields a get response carries, each reported on
// stderr. Any other unknown field is an error: the API rejects it.
func readAIPreferenceDocument(opts Options, path string) (n8n.AIPreferenceRequest, error) {
	var request n8n.AIPreferenceRequest
	reader := opts.Streams.In
	if path != "-" {
		file, err := os.Open(path)
		if err != nil {
			return request, fmt.Errorf("open AI preference input %q: %w", path, err)
		}
		defer file.Close()
		reader = file
	}
	raw, err := io.ReadAll(io.LimitReader(reader, maxAIPreferenceDocument+1))
	if err != nil {
		return request, fmt.Errorf("read AI preference JSON: %w", err)
	}
	if len(raw) > maxAIPreferenceDocument {
		return request, fmt.Errorf("AI preference JSON exceeds %d bytes", maxAIPreferenceDocument)
	}
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		if err == nil {
			err = fmt.Errorf("want a JSON object")
		}
		return request, fmt.Errorf("decode AI preference JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return request, fmt.Errorf("decode AI preference JSON: multiple documents are not allowed")
		}
		return request, fmt.Errorf("decode AI preference JSON: %w", err)
	}
	for _, field := range n8n.AIPreferenceReadOnlyFields {
		if _, ok := fields[field]; ok {
			delete(fields, field)
			fmt.Fprintf(opts.Streams.Err, "Dropped read-only field %s.\n", field)
		}
	}
	cleaned, err := json.Marshal(fields)
	if err != nil {
		return request, fmt.Errorf("decode AI preference JSON: %w", err)
	}
	strict := json.NewDecoder(bytes.NewReader(cleaned))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&request); err != nil {
		return request, fmt.Errorf("decode AI preference JSON: %w (writable fields: content, scope, projectId, userId)", err)
	}
	return request, nil
}

type aiPreferenceDeleteFlags struct {
	aiPreferenceReadFlags
	yes bool
}

type aiPreferenceMutation struct {
	Action string `json:"action"`
	ID     string `json:"id"`
}

func newAIPreferenceDeleteCommand(opts Options) *cobra.Command {
	var f aiPreferenceDeleteFlags
	cmd := &cobra.Command{
		Use:   "delete <preference-id>",
		Short: "Permanently delete an AI preference",
		Long: "Permanently delete one AI preference. The n8n AI features stop following\n" +
			"it; this cannot be undone. Interactive runs ask for confirmation;\n" +
			"non-interactive runs require --yes. Requires aiPreference:delete and n8n\n" +
			"2.50 or later.",
		Example: "  n8n ai-preference delete PREFERENCE_ID\n" +
			"  n8n ai-preference delete PREFERENCE_ID --yes --output json",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutput(f.output); err != nil {
				return err
			}
			if err := n8n.ValidateAIPreferenceID(args[0]); err != nil {
				return err
			}
			client, resolution, err := opts.apiClient(f.instance)
			if err != nil {
				return err
			}
			question := fmt.Sprintf("Permanently delete AI preference %q from %s? This cannot be undone.", args[0], resolution.URL)
			if err := opts.confirmer(f.yes).Confirm(question); err != nil {
				return err
			}
			if err := client.DeleteAIPreference(cmd.Context(), args[0]); err != nil {
				return aiPreferenceAPIError(err, resolution, "delete", args[0])
			}
			result := aiPreferenceMutation{Action: "deleted", ID: args[0]}
			if f.output == outputJSON {
				return writeJSON(opts.Streams.Out, result)
			}
			tw := tabwriter.NewWriter(opts.Streams.Out, 0, 0, 2, ' ', 0)
			fmt.Fprintf(tw, "Deleted:\t%s\n", result.ID)
			fmt.Fprintf(tw, "Instance:\t%s\n", resolution.URL)
			return tw.Flush()
		},
	}
	f.register(cmd, `JSON is {"action":"deleted","id":...}`)
	cmd.Flags().BoolVar(&f.yes, "yes", false, "confirm permanent deletion without prompting (required when stdin is not interactive)")
	return cmd
}

func writeAIPreferenceResult(opts Options, resolution config.Resolution, heading string, p *n8n.AIPreference, output string) error {
	if output == outputJSON {
		return writeJSON(opts.Streams.Out, p)
	}
	tw := tabwriter.NewWriter(opts.Streams.Out, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "%s:\t%s\n", heading, p.ID)
	fmt.Fprintf(tw, "Scope:\t%s\n", emptyDash(p.Scope))
	if project := derefString(p.ProjectID); project != "" {
		fmt.Fprintf(tw, "Project:\t%s\n", project)
	}
	if user := derefString(p.UserID); user != "" {
		fmt.Fprintf(tw, "User:\t%s\n", user)
	}
	fmt.Fprintf(tw, "Source:\t%s\n", emptyDash(p.Source))
	fmt.Fprintf(tw, "Instance:\t%s\n", resolution.URL)
	fmt.Fprintf(tw, "Created:\t%s\n", emptyDash(p.CreatedAt))
	fmt.Fprintf(tw, "Updated:\t%s\n", emptyDash(p.UpdatedAt))
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(opts.Streams.Out, "\n%s\n", p.Content)
	return err
}

// aiPreferenceAPIError names the aiPreference scope a denied action needs and
// explains the 404 an instance before n8n 2.50 answers and the 409 a
// duplicate or full scope answers. subject is the preference ID, or the scope
// for create.
func aiPreferenceAPIError(err error, resolution config.Resolution, action, subject string) error {
	switch {
	case n8n.IsForbidden(err):
		need := allOf("aiPreference:" + action)
		extra := alternativeCause + "the user lacks the permission for that scope: aiPreference:" + action +
			" for the instance or another user, projectAiPreference:" + action + " in the project."
		if action == "update" {
			extra = "moving a preference to another scope also needs the aiPreference:create and aiPreference:delete API key scopes; " + extra
		}
		return forbiddenScopeError(err, resolution, "AI preference "+action, need, extra, aiPreferenceResource)
	case n8n.IsNotFound(err) && promotionRouteMissing(err):
		return fmt.Errorf("%s does not serve AI preferences (404): they need n8n 2.50 or later; run %s to see what this instance offers: %w", resolution.URL, discoverHint(aiPreferenceResource), err)
	case n8n.IsNotFound(err) && action == "create":
		return fmt.Errorf("%s could not find the project or user of the new AI preference (404): check --project-id with 'n8n project list' and --user-id with 'n8n user list': %w", resolution.URL, err)
	case n8n.IsNotFound(err):
		return fmt.Errorf("%s has no AI preference %q you can read (404), or the project or user it names does not exist: check the ID with 'n8n ai-preference list': %w", resolution.URL, subject, err)
	case n8n.IsConflict(err):
		return fmt.Errorf("%s refused the AI preference %s (409), so nothing changed: the scope already has a preference with the same text, or already holds %d preferences; change the text, or edit or delete one (find them with 'n8n ai-preference list --scope SCOPE'): %w", resolution.URL, action, n8n.MaxAIPreferencesPerScope, err)
	case (action == "create" || action == "update") && n8n.IsStatus(err, http.StatusBadRequest):
		return fmt.Errorf("%s rejected the AI preference %s (400), so nothing changed: check content (1 to 2000 characters), scope, and that projectId is set only for scope project and userId only for scope user: %w", resolution.URL, action, err)
	default:
		return apiError(err, resolution, aiPreferenceResource)
	}
}
