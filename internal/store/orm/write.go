package orm

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

func (q *Query) Insert(ctx context.Context, values map[string]any) (int64, error) {
	if !validIdentifier(q.table) {
		return 0, fmt.Errorf("invalid table name %q", q.table)
	}
	if len(values) == 0 {
		return 0, errors.New("insert requires at least one column")
	}

	columns, args, err := orderedValues(values)
	if err != nil {
		return 0, err
	}
	placeholders := make([]string, len(args))
	for i := range args {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	statement := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		q.table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)
	return q.client.execute(ctx, statement, args...)
}

func (q *Query) Update(ctx context.Context, values map[string]any) (int64, error) {
	if !validIdentifier(q.table) {
		return 0, fmt.Errorf("invalid table name %q", q.table)
	}
	if len(q.filters) == 0 {
		return 0, errors.New("update requires at least one filter")
	}
	if len(values) == 0 {
		return 0, errors.New("update requires at least one column")
	}

	columns, args, err := orderedValues(values)
	if err != nil {
		return 0, err
	}
	var statement strings.Builder
	fmt.Fprintf(&statement, "UPDATE %s SET ", q.table)
	for i, column := range columns {
		if i > 0 {
			statement.WriteString(", ")
		}
		fmt.Fprintf(&statement, "%s = $%d", column, i+1)
	}
	where, args, err := q.writeWhere(statement.String(), args)
	if err != nil {
		return 0, err
	}
	statement.Reset()
	statement.WriteString(where)
	return q.client.execute(ctx, statement.String(), args...)
}

func (q *Query) Delete(ctx context.Context) (int64, error) {
	if !validIdentifier(q.table) {
		return 0, fmt.Errorf("invalid table name %q", q.table)
	}
	if len(q.filters) == 0 {
		return 0, errors.New("delete requires at least one filter")
	}

	statement := "DELETE FROM " + q.table
	statement, args, err := q.writeWhere(statement, nil)
	if err != nil {
		return 0, err
	}
	return q.client.execute(ctx, statement, args...)
}

func (q *Query) writeWhere(statement string, args []any) (string, []any, error) {
	var where strings.Builder
	where.WriteString(statement)
	where.WriteString(" WHERE ")
	for i, item := range q.filters {
		if !validIdentifier(item.column) {
			return "", nil, fmt.Errorf("invalid filter column %q", item.column)
		}
		if i > 0 {
			where.WriteString(" AND ")
		}
		where.WriteString(item.column)
		where.WriteByte(' ')
		where.WriteString(item.operator)
		if item.operator != "IS NULL" && item.operator != "IS NOT NULL" {
			args = append(args, item.value)
			fmt.Fprintf(&where, " $%d", len(args))
		}
	}
	return where.String(), args, nil
}

func orderedValues(values map[string]any) ([]string, []any, error) {
	columns := make([]string, 0, len(values))
	for column := range values {
		if !identifierPattern.MatchString(column) || strings.Contains(column, ".") {
			return nil, nil, fmt.Errorf("invalid column name %q", column)
		}
		columns = append(columns, column)
	}
	sort.Strings(columns)
	args := make([]any, 0, len(columns))
	for _, column := range columns {
		args = append(args, values[column])
	}
	return columns, args, nil
}

func (c *Client) execute(ctx context.Context, statement string, args ...any) (int64, error) {
	if c == nil || c.db == nil {
		return 0, errors.New("ORM client has no database connection")
	}

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin write transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, statement, args...)
	if err != nil {
		return 0, fmt.Errorf("execute write query: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("read affected row count: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit write transaction: %w", err)
	}
	return affected, nil
}
