package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

const datasetUsage = `Usage: mozaik dataset <command> [options]

Work with the tenant's datasets, as the signed-in user:

  list                              Each dataset's tables, rows and status
  sql SQL [--param k=v]...          Run a SELECT over the dataset tables, read-only
  query DATASET NAME [--param k=v]  Run a named query the active package declares
  import DATASET TABLE FILE         Load a CSV or JSON file into a table
  feed list|run|runs                Run the feeds that fill tables from your systems

Queries run with your access and print PostgreSQL's reason when they fail. Run
mozaik dataset <command> --help for a command's options.
`

// Batches stay well inside the tenant's limits (50,000 rows and 20 MB per batch).
const (
	batchRows  = 20_000
	batchBytes = 8 << 20
)

// shownRows is how many rows a query returns in the terminal by default.
const shownRows = 50

func (a app) datasetCommand(args []string, config string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(a.out, datasetUsage)
		if len(args) == 0 {
			return usageError{"a dataset command is required"}
		}
		return nil
	}
	switch args[0] {
	case "list":
		return a.datasetList(args[1:], config)
	case "sql", "query":
		return a.datasetQuery(args[0], args[1:], config)
	case "import":
		return a.datasetImport(args[1:], config)
	case "feed", "feeds":
		return a.feedCommand(args[1:], config)
	}
	return usageError{"unknown dataset command " + args[0] + "\n\n" + datasetUsage}
}

// datasets connects to the project's tenant.
func (a app) datasets(config string) (tenant.Datasets, string, error) {
	p, err := a.loadProject(config)
	if err != nil {
		return nil, "", err
	}
	u, t, err := tenant.Connection(p.config.Object("tenant"), "", "")
	if err != nil {
		return nil, "", err
	}
	client, ok := a.tenant(u, t).(tenant.Datasets)
	if !ok {
		return nil, "", errors.New("this tenant client cannot reach datasets")
	}
	return client, t, nil
}

func (a app) datasetList(args []string, config string) error {
	fs := newFlags("dataset list", "Usage: mozaik dataset list [--json]\n\nList each dataset's tables with their rows, status and last import.", a)
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	if positional, err := flags(fs, args); err != nil {
		return err
	} else if len(positional) > 0 {
		return usageError{"dataset list takes no arguments"}
	}
	client, _, err := a.datasets(config)
	if err != nil {
		return err
	}
	list, err := client.DatasetList()
	if err != nil {
		return err
	}
	if *asJSON {
		return a.printJSON(list)
	}
	if len(list) == 0 {
		fmt.Fprintln(a.out, "No datasets: the active configuration declares none")
	}
	for _, d := range list {
		fmt.Fprintln(a.out, d.Key)
		for _, t := range d.Tables {
			last := "never imported"
			if t.LastImportAt != nil {
				last = "last import " + *t.LastImportAt
			}
			fmt.Fprintf(a.out, "  %-28s %9d rows  %-16s %s\n", t.Name, t.RowCount, t.Status, last)
		}
	}
	return nil
}

// paramFlags collects repeated --param name=value options. A value that is valid JSON (a number,
// true, false, null or a quoted string) is sent as such, anything else as text.
type paramFlags map[string]any

func (p paramFlags) String() string { return "" }

func (p paramFlags) Set(value string) error {
	name, text, ok := strings.Cut(value, "=")
	if !ok || name == "" {
		return errors.New("a parameter is name=value")
	}
	var parsed any
	if json.Unmarshal([]byte(text), &parsed) == nil {
		switch parsed.(type) {
		case float64, bool, nil, string:
			p[name] = parsed
			return nil
		}
	}
	p[name] = text
	return nil
}

func (a app) datasetQuery(command string, args []string, config string) error {
	usage := "Usage: mozaik dataset sql SQL [--param name=value]... [--rows N] [--json]\n\n" +
		"Run a SELECT over the tenant's dataset tables, read-only and with your access, as a named\n" +
		"query would run: write <dataset>.<table> or the table name, and :name for a parameter. Use it\n" +
		"to try a query before declaring it in the package."
	want := 1
	if command == "query" {
		usage = "Usage: mozaik dataset query DATASET NAME [--param name=value]... [--rows N] [--json]\n\n" +
			"Run a named query of the active configuration, as an app runs it."
		want = 2
	}
	fs := newFlags("dataset "+command, usage, a)
	params := paramFlags{}
	fs.Var(params, "param", "A parameter, name=value (repeatable)")
	rows := fs.Int("rows", shownRows, "At most this many rows (1 to 10000)")
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != want {
		return usageError{usage}
	}
	if *rows < 1 || *rows > 10_000 {
		return usageError{"--rows must be 1 to 10000"}
	}
	client, _, err := a.datasets(config)
	if err != nil {
		return err
	}
	var result tenant.QueryResult
	if command == "sql" {
		result, err = client.DatasetSQL(positional[0], params, *rows)
	} else {
		result, err = client.DatasetNamed(positional[0], positional[1], params, *rows)
	}
	if err != nil {
		return err
	}
	if *asJSON {
		raw, err := ojson.Parse(result.Raw)
		if err != nil {
			return err
		}
		data, err := ojson.Indented(raw)
		if err != nil {
			return err
		}
		a.out.Write(data)
		return nil
	}
	a.printRows(result)
	return nil
}

// printRows writes a result as tab-separated lines, with the column names first.
func (a app) printRows(r tenant.QueryResult) {
	names := make([]string, len(r.Columns))
	for i, c := range r.Columns {
		names[i] = c.Name
	}
	fmt.Fprintln(a.out, strings.Join(names, "\t"))
	for _, row := range r.Rows {
		cells := make([]string, len(row))
		for i, v := range row {
			switch v := v.(type) {
			case nil:
				cells[i] = ""
			case string:
				cells[i] = strings.NewReplacer("\t", " ", "\n", " ").Replace(v)
			default:
				data, _ := json.Marshal(v)
				cells[i] = string(data)
			}
		}
		fmt.Fprintln(a.out, strings.Join(cells, "\t"))
	}
	more := ""
	if r.Truncated {
		more = ", more rows exist (raise --rows)"
	}
	fmt.Fprintf(a.err, "%d row(s) in %d ms%s\n", r.RowCount, r.ElapsedMs, more)
}

func (a app) printJSON(value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	a.out.Write(append(data, '\n'))
	return nil
}

// batch is one request's rows, and where each row starts in the file (for error messages).
type batch struct {
	body   []byte
	starts []int64 // CSV: the file line of each batch line; JSON: the file row of each batch row
	rows   int
}

func (a app) datasetImport(args []string, config string) error {
	usage := "Usage: mozaik dataset import DATASET TABLE FILE [--mode replace|upsert] [--delimiter C]\n" +
		"       [--max-rejected N] [--yes] [--json]\n\n" +
		"Load a file into a dataset table. FILE is CSV with a header row naming the columns, or JSON:\n" +
		"an array of objects keyed by column (or {\"rows\": [...]}). replace (the default) swaps the\n" +
		"whole table when the import commits; upsert merges rows by the table's key. Rows are sent in\n" +
		"batches and nothing changes until every batch is accepted; with any rejected row (more than\n" +
		"--max-rejected) nothing changes at all. Running the same file again is recognised. It shows\n" +
		"what the table holds and asks before changing it."
	fs := newFlags("dataset import", usage, a)
	mode := fs.String("mode", "replace", "replace or upsert")
	delimiter := fs.String("delimiter", ",", "CSV field delimiter, one character")
	maxRejected := fs.Int("max-rejected", 0, "Rows that may be rejected before the import fails")
	yes := fs.Bool("yes", false, "Import without asking (for scripts)")
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 3 {
		return usageError{usage}
	}
	dataset, table, file := positional[0], positional[1], positional[2]
	*mode = strings.ToUpper(*mode)
	if *mode != "REPLACE" && *mode != "UPSERT" {
		return usageError{"--mode must be replace or upsert"}
	}
	if utf8.RuneCountInString(*delimiter) != 1 || strings.ContainsAny(*delimiter, "\"\r\n") {
		return usageError{"--delimiter must be one character other than a quote or a line break"}
	}
	if *maxRejected < 0 {
		return usageError{"--max-rejected must be 0 or more"}
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	isJSON := strings.EqualFold(filepath.Ext(file), ".json")
	var batches []batch
	if isJSON {
		batches, err = jsonBatches(data)
	} else {
		batches, err = csvBatches(data, []rune(*delimiter)[0])
	}
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	total := 0
	for _, b := range batches {
		total += b.rows
	}
	if total == 0 {
		return fmt.Errorf("%s has no rows", file)
	}

	client, tenantID, err := a.datasets(config)
	if err != nil {
		return err
	}
	current, err := client.DatasetTable(dataset, table)
	if err != nil {
		return err
	}

	// The same file, table and mode make the same key: a rerun resumes an import of it that is
	// still open, and a table whose last committed import was of this file holds it already. An
	// import of the file that is over (committed and since replaced, failed, aborted or expired)
	// is not resumed: this run begins a new one, with the key numbered.
	sum := sha256.New()
	fmt.Fprintf(sum, "%s\x00%s\x00%s\x00%s\x00", dataset, table, *mode, *delimiter)
	sum.Write(data)
	key := "cli-" + hex.EncodeToString(sum.Sum(nil))[:40]
	imports, err := client.Imports(dataset, table, 100)
	if err != nil {
		return err
	}
	last, next := importHistory(imports, table, key)
	if last != nil && ofKey(last.IdempotencyKey, key) && current.Status == "READY" {
		if *asJSON {
			full, err := client.ImportStatus(last.ID)
			if err != nil {
				return err
			}
			return a.printImport(full, true)
		}
		fmt.Fprintf(a.out, "Nothing imported: the last import committed into %s.%s was this file with mode %s, so the table is unchanged.\n", dataset, table, *mode)
		fmt.Fprintf(a.out, "That import (%s): %d received, %d inserted, %d updated, %d unchanged, %d deleted, %d rejected\n",
			last.ID, last.Received, last.Inserted, last.Updated, last.Unchanged, last.Deleted, last.Rejected)
		return nil
	}

	verb := fmt.Sprintf("replace the %d row(s) of %s.%s with %d row(s) from %s", current.RowCount, dataset, table, total, filepath.Base(file))
	if *mode == "UPSERT" {
		verb = fmt.Sprintf("merge %d row(s) from %s into %s.%s (%d row(s), key %s)", total, filepath.Base(file), dataset, table, current.RowCount, strings.Join(current.Key, ", "))
	}
	if !*yes {
		if !a.interactive {
			return errors.New("an import needs a confirmation; run it in a terminal, or pass --yes")
		}
		fmt.Fprintf(a.out, "This will %s on tenant %s. Continue? [y/N] ", verb, tenantID)
		answer, _ := bufio.NewReader(a.in).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
			return errors.New("nothing imported")
		}
	}

	request := tenant.ImportRequest{Mode: *mode, IdempotencyKey: next, MaxRejected: maxRejected}
	if !isJSON {
		request.Csv = &tenant.CsvFormat{Delimiter: *delimiter, Header: true, NullToken: ""}
	}
	started, err := client.ImportBegin(dataset, table, request)
	if err != nil {
		return err
	}
	if !resumable(started) {
		// The key was used by an import older than the tenant lists, and that one is over.
		request.IdempotencyKey = key + "-" + strconv.FormatInt(time.Now().UnixMilli(), 36)
		if started, err = client.ImportBegin(dataset, table, request); err != nil {
			return err
		}
	}
	done, err := a.sendAndCommit(client, started, batches, isJSON, *asJSON)
	if err != nil {
		return err
	}
	return a.printImport(done, *asJSON)
}

// sendAndCommit sends an open import's batches (none when its rows were all sent before) and
// commits it, waiting for a commit that a worker makes in the background. quiet leaves out the
// progress lines. A rejected row stops it: the import fails and the table is unchanged.
func (a app) sendAndCommit(client tenant.Datasets, started tenant.ImportStatus, batches []batch, isJSON, quiet bool) (tenant.ImportStatus, error) {
	contentType := "text/csv"
	if isJSON {
		contentType = "application/json"
	}
	if started.Status == "COMMITTING" {
		// Every row was sent before; its commit is under way or failed. Commit it (again).
		batches = nil
	}
	for seq, b := range batches {
		result, err := client.ImportBatch(started.ID, seq, contentType, b.body)
		if err != nil {
			client.ImportAbort(started.ID)
			return tenant.ImportStatus{}, err
		}
		if result.Status != "OPEN" {
			for _, e := range result.Errors {
				where := "row"
				if !isJSON {
					where = "line"
				}
				at := e.Line
				if e.Line >= 1 && int(e.Line) <= len(b.starts) {
					at = b.starts[e.Line-1]
				}
				column := ""
				if e.Column != "" {
					column = " (" + e.Column + ")"
				}
				fmt.Fprintf(a.out, "  ! %s %d%s: %s\n", where, at, column, e.Reason)
			}
			return tenant.ImportStatus{}, fmt.Errorf("the import failed with %d rejected row(s) in batch %d; nothing was changed", result.Rejected, seq+1)
		}
		if len(batches) > 1 && !quiet {
			fmt.Fprintf(a.err, "sent batch %d of %d (%d rows)\n", seq+1, len(batches), b.rows)
		}
	}
	done, err := client.ImportCommit(started.ID)
	if err != nil {
		return tenant.ImportStatus{}, err
	}
	if done.Status == "COMMITTING" && done.CommitError == nil {
		if !quiet {
			fmt.Fprintf(a.err, "committing %d rows in the background\n", done.Received)
		}
		// Same pace and patience as waiting for a feed run.
		deadline := time.Now().Add(feedWait)
		for done.Status == "COMMITTING" && done.CommitError == nil {
			if time.Now().After(deadline) {
				return tenant.ImportStatus{}, fmt.Errorf("import %s is still committing; commit it again later to see the result", done.ID)
			}
			time.Sleep(feedPoll)
			if done, err = client.ImportStatus(started.ID); err != nil {
				return tenant.ImportStatus{}, err
			}
		}
	}
	return done, nil
}

func (a app) printImport(s tenant.ImportStatus, asJSON bool) error {
	if asJSON {
		raw, err := ojson.Parse(s.Raw)
		if err != nil {
			return err
		}
		data, err := ojson.Indented(raw)
		if err != nil {
			return err
		}
		a.out.Write(data)
		return nil
	}
	fmt.Fprintf(a.out, "%s.%s: %s, %d received, %d inserted, %d updated, %d unchanged, %d deleted, %d rejected\n",
		s.Dataset, s.Table, strings.ToLower(s.Status), s.Received, s.Inserted, s.Updated, s.Unchanged, s.Deleted, s.Rejected)
	for _, e := range s.ErrorSamples {
		fmt.Fprintf(a.out, "  ! line %d %s: %s\n", e.Line, e.Column, e.Reason)
	}
	if s.CommitError != nil {
		return fmt.Errorf("the import could not be committed: %s; run the same import again to retry", *s.CommitError)
	}
	if s.Status != "COMMITTED" {
		return fmt.Errorf("the import is %s", strings.ToLower(s.Status))
	}
	return nil
}

// csvBatches splits a CSV file into batches that each repeat the header. Records are parsed and
// written again, so a quoted field with a line break stays inside its record.
func csvBatches(data []byte, delimiter rune) ([]batch, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("the file is empty")
	}
	if err != nil {
		return nil, err
	}
	var batches []batch
	var current *batch
	var buffer bytes.Buffer
	var writer *csv.Writer
	flush := func() {
		if current != nil && current.rows > 0 {
			writer.Flush()
			current.body = append([]byte(nil), buffer.Bytes()...)
			batches = append(batches, *current)
		}
		current = nil
	}
	start := func() {
		buffer.Reset()
		writer = csv.NewWriter(&buffer)
		writer.Comma = delimiter
		writer.Write(header)
		current = &batch{}
		for i := 0; i <= newlines(header); i++ {
			current.starts = append(current.starts, 1)
		}
	}
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if current == nil {
			start()
		}
		fileLine, _ := reader.FieldPos(0)
		writer.Write(record)
		for i := 0; i <= newlines(record); i++ {
			current.starts = append(current.starts, int64(fileLine+i))
		}
		current.rows++
		if current.rows >= batchRows || buffer.Len() >= batchBytes {
			flush()
		}
	}
	flush()
	return batches, nil
}

func newlines(record []string) int {
	n := 0
	for _, f := range record {
		n += strings.Count(f, "\n")
	}
	return n
}

// jsonBatches splits an array of row objects, or {"rows": [...]}, into {"rows": [...]} batches.
func jsonBatches(data []byte) ([]batch, error) {
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		var wrapped struct {
			Rows []json.RawMessage `json:"rows"`
		}
		if json.Unmarshal(data, &wrapped) != nil || wrapped.Rows == nil {
			return nil, errors.New("expected a JSON array of objects, or {\"rows\": [...]}")
		}
		rows = wrapped.Rows
	}
	var batches []batch
	for start := 0; start < len(rows); {
		b := batch{}
		var body bytes.Buffer
		body.WriteString(`{"rows":[`)
		i := start
		for ; i < len(rows) && b.rows < batchRows && body.Len() < batchBytes; i++ {
			trimmed := bytes.TrimSpace(rows[i])
			if len(trimmed) == 0 || trimmed[0] != '{' {
				return nil, fmt.Errorf("row %d is not an object", i+1)
			}
			if b.rows > 0 {
				body.WriteByte(',')
			}
			body.Write(trimmed)
			b.rows++
			b.starts = append(b.starts, int64(i+1))
		}
		body.WriteString("]}")
		b.body = body.Bytes()
		batches = append(batches, b)
		start = i
	}
	return batches, nil
}
