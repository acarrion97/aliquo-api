package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	identifierPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)?$`)
	selectPattern     = regexp.MustCompile(`(?i)^select\b`)
	selectionPattern  = regexp.MustCompile(`(?i)^(\*|[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)?)(\s+as\s+[a-zA-Z_][a-zA-Z0-9_]*)?$`)
)

// Client exposes a Supabase-inspired query API over PostgreSQL.
type Client struct {
	db *sql.DB
}

func New(db *sql.DB) *Client {
	return &Client{db: db}
}

func (c *Client) From(table string) *Query {
	return &Query{client: c, table: table}
}

type filter struct {
	column   string
	operator string
	value    any
}

type join struct {
	kind  string
	table string
	left  string
	right string
}

type ordering struct {
	column    string
	ascending bool
}

type Query struct {
	client   *Client
	table    string
	columns  []string
	filters  []filter
	joins    []join
	ordering []ordering
	limit    int
	hasLimit bool
	offset   int
}

func (q *Query) Select(columns ...string) *Query {
	q.columns = append([]string(nil), columns...)
	return q
}

func (q *Query) Eq(column string, value any) *Query {
	if value == nil {
		return q.IsNull(column)
	}
	return q.addFilter(column, "=", value)
}

func (q *Query) Neq(column string, value any) *Query {
	if value == nil {
		return q.NotNull(column)
	}
	return q.addFilter(column, "<>", value)
}

func (q *Query) Gt(column string, value any) *Query {
	return q.addFilter(column, ">", value)
}

func (q *Query) Gte(column string, value any) *Query {
	return q.addFilter(column, ">=", value)
}

func (q *Query) Lt(column string, value any) *Query {
	return q.addFilter(column, "<", value)
}

func (q *Query) Lte(column string, value any) *Query {
	return q.addFilter(column, "<=", value)
}

func (q *Query) Like(column string, value string) *Query {
	return q.addFilter(column, "LIKE", value)
}

func (q *Query) ILike(column string, value string) *Query {
	return q.addFilter(column, "ILIKE", value)
}

func (q *Query) IsNull(column string) *Query {
	return q.addFilter(column, "IS NULL", nil)
}

func (q *Query) NotNull(column string) *Query {
	return q.addFilter(column, "IS NOT NULL", nil)
}

func (q *Query) addFilter(column, operator string, value any) *Query {
	q.filters = append(q.filters, filter{column: column, operator: operator, value: value})
	return q
}

func (q *Query) InnerJoin(table, leftColumn, rightColumn string) *Query {
	q.joins = append(q.joins, join{kind: "INNER JOIN", table: table, left: leftColumn, right: rightColumn})
	return q
}

func (q *Query) Order(column string, ascending bool) *Query {
	q.ordering = append(q.ordering, ordering{column: column, ascending: ascending})
	return q
}

func (q *Query) Limit(limit int) *Query {
	q.limit = limit
	q.hasLimit = true
	return q
}

func (q *Query) Offset(offset int) *Query {
	q.offset = offset
	return q
}

// SQL builds a parameterized SELECT statement without executing it.
func (q *Query) SQL() (string, []any, error) {
	if !validIdentifier(q.table) {
		return "", nil, fmt.Errorf("invalid table name %q", q.table)
	}
	if len(q.columns) == 0 {
		return "", nil, errors.New("select at least one column")
	}
	for _, column := range q.columns {
		if !selectionPattern.MatchString(column) {
			return "", nil, fmt.Errorf("invalid selected column %q", column)
		}
	}

	var sql strings.Builder
	sql.WriteString("SELECT ")
	sql.WriteString(strings.Join(q.columns, ", "))
	sql.WriteString(" FROM ")
	sql.WriteString(q.table)

	for _, item := range q.joins {
		if !validIdentifier(item.table) || !validIdentifier(item.left) || !validIdentifier(item.right) {
			return "", nil, fmt.Errorf("invalid join identifiers for table %q", item.table)
		}
		fmt.Fprintf(&sql, " %s %s ON %s = %s", item.kind, item.table, item.left, item.right)
	}

	args := make([]any, 0, len(q.filters)+2)
	if len(q.filters) > 0 {
		sql.WriteString(" WHERE ")
		for i, item := range q.filters {
			if !validIdentifier(item.column) {
				return "", nil, fmt.Errorf("invalid filter column %q", item.column)
			}
			if i > 0 {
				sql.WriteString(" AND ")
			}
			sql.WriteString(item.column)
			sql.WriteByte(' ')
			sql.WriteString(item.operator)
			if item.operator != "IS NULL" && item.operator != "IS NOT NULL" {
				args = append(args, item.value)
				fmt.Fprintf(&sql, " $%d", len(args))
			}
		}
	}

	for i, item := range q.ordering {
		if !validIdentifier(item.column) {
			return "", nil, fmt.Errorf("invalid order column %q", item.column)
		}
		if i == 0 {
			sql.WriteString(" ORDER BY ")
		} else {
			sql.WriteString(", ")
		}
		sql.WriteString(item.column)
		if item.ascending {
			sql.WriteString(" ASC")
		} else {
			sql.WriteString(" DESC")
		}
	}

	if q.limit < 0 || q.offset < 0 {
		return "", nil, errors.New("limit and offset must not be negative")
	}
	if q.hasLimit {
		args = append(args, q.limit)
		fmt.Fprintf(&sql, " LIMIT $%d", len(args))
	}
	if q.offset > 0 {
		args = append(args, q.offset)
		fmt.Fprintf(&sql, " OFFSET $%d", len(args))
	}
	return sql.String(), args, nil
}

// All runs the query in a read-only transaction and lets scan consume its rows.
func (q *Query) All(ctx context.Context, scan func(*sql.Rows) error) error {
	statement, args, err := q.SQL()
	if err != nil {
		return err
	}
	return q.client.selectRows(ctx, statement, scan, args...)
}

// SelectSQL executes a custom, single-statement SELECT in a read-only transaction.
func (c *Client) SelectSQL(ctx context.Context, statement string, scan func(*sql.Rows) error, args ...any) error {
	if !isSelectOnly(statement) {
		return errors.New("custom SQL must be a single SELECT statement without comments or semicolons")
	}
	return c.selectRows(ctx, statement, scan, args...)
}

func (c *Client) selectRows(ctx context.Context, statement string, scan func(*sql.Rows) error, args ...any) error {
	if c == nil || c.db == nil {
		return errors.New("ORM client has no database connection")
	}
	if scan == nil {
		return errors.New("row scanner callback is required")
	}

	tx, err := c.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return fmt.Errorf("begin read-only transaction: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, statement, args...)
	if err != nil {
		return fmt.Errorf("execute SELECT: %w", err)
	}
	scanErr := scan(rows)
	rowsErr := rows.Err()
	closeErr := rows.Close()
	if scanErr != nil {
		return fmt.Errorf("scan SELECT results: %w", scanErr)
	}
	if rowsErr != nil {
		return fmt.Errorf("read SELECT results: %w", rowsErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close SELECT results: %w", closeErr)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("finish read-only transaction: %w", err)
	}
	return nil
}

func validIdentifier(identifier string) bool {
	return identifierPattern.MatchString(identifier)
}

func isSelectOnly(statement string) bool {
	trimmed := strings.TrimSpace(statement)
	if !selectPattern.MatchString(trimmed) {
		return false
	}
	return !strings.ContainsAny(trimmed, ";") &&
		!strings.Contains(trimmed, "--") &&
		!strings.Contains(trimmed, "/*") &&
		!strings.Contains(trimmed, "*/")
}
