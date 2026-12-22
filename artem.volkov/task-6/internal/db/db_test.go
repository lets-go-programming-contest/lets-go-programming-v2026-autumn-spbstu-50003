package db_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wolfmano/task-6/internal/db"
)

var (
	errQuery = errors.New("query failed")
	errRead  = errors.New("read failed")
)

type nameMethod struct {
	name  string
	query string
	get   func(db.DBService) ([]string, error)
	names []string
}

type nameCase struct {
	name    string
	rows    *sqlmock.Rows
	want    []string
	cause   error
	message string
}

func TestNames(t *testing.T) {
	t.Parallel()

	methods := []nameMethod{
		{"GetNames", "SELECT name FROM users", db.DBService.GetNames, []string{"Anna", "Ivan", "Anna"}},
		{"GetUniqueNames", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Anna", "Ivan"}},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			rows := sqlmock.NewRows([]string{"name"})
			for _, name := range method.names {
				rows.AddRow(name)
			}

			cases := []nameCase{
				{name: "success", rows: rows, want: method.names},
				{name: "empty", rows: sqlmock.NewRows([]string{"name"})},
				{name: "query error", cause: errQuery, message: "db query:"},
				{
					name:    "null name",
					rows:    sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil),
					message: "rows scanning:",
				},
				{
					name:    "read error",
					rows:    sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Ivan").RowError(1, errRead),
					cause:   errRead,
					message: "rows error:",
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()

					checkNames(t, method, tc)
				})
			}
		})
	}
}

func newService(t *testing.T, queryText string, tc nameCase) db.DBService {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		mock.ExpectClose()

		if err := conn.Close(); err != nil {
			t.Error(err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	query := mock.ExpectQuery(queryText)

	if tc.rows == nil {
		query.WillReturnError(tc.cause)
	} else {
		query.WillReturnRows(tc.rows).RowsWillBeClosed()
	}

	return db.New(conn)
}

func checkNames(t *testing.T, method nameMethod, tc nameCase) {
	t.Helper()

	got, err := method.get(newService(t, method.query, tc))
	if tc.message == "" {
		if err != nil || !slices.Equal(got, tc.want) {
			t.Fatalf("got %v, %v, want %v, nil", got, err, tc.want)
		}

		return
	}

	if got != nil || err == nil || !strings.HasPrefix(err.Error(), tc.message) {
		t.Fatalf("got %v, %v, want nil and error starting with %q", got, err, tc.message)
	}

	if tc.cause != nil && !errors.Is(err, tc.cause) {
		t.Errorf("error %v does not wrap %v", err, tc.cause)
	}
}
