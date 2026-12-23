package db_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/neBr3aD/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Anna", "Boris", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, db.DBService.GetUniqueNames, "SELECT DISTINCT name FROM users", []string{"Anna", "Boris"})
}

func testNames(t *testing.T, getNames func(db.DBService) ([]string, error), query string, wantNames []string) {
	t.Helper()

	names := sqlmock.NewRows([]string{"name"})
	for _, name := range wantNames {
		names.AddRow(name)
	}

	queryErr := errors.New("database unavailable")
	rowsErr := errors.New("row read interrupted")
	tests := []struct {
		name       string
		rows       *sqlmock.Rows
		queryErr   error
		wantErr    error
		wantPrefix string
		wantNames  []string
	}{
		{
			name:      "returns all rows in order",
			rows:      names,
			wantNames: wantNames,
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:     "query error",
			queryErr: queryErr,
			wantErr:  queryErr,
		},
		{
			name:       "scan error discards earlier rows",
			rows:       sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil),
			wantPrefix: "rows scanning:",
		},
		{
			name:    "iteration error discards earlier rows",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Boris").RowError(1, rowsErr),
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatalf("create SQL mock: %v", err)
			}
			t.Cleanup(func() {
				_ = conn.Close()
			})

			expectation := mock.ExpectQuery(query).WithoutArgs()
			if tt.queryErr != nil {
				expectation.WillReturnError(tt.queryErr)
			} else {
				expectation.WillReturnRows(tt.rows).RowsWillBeClosed()
			}

			got, err := getNames(db.New(conn))
			checkNames(t, got, err, tt.wantNames, tt.wantErr, tt.wantPrefix)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func checkNames(t *testing.T, got []string, err error, want []string, wantErr error, wantPrefix string) {
	t.Helper()

	switch {
	case wantPrefix != "":
		if err == nil || !strings.HasPrefix(err.Error(), wantPrefix) {
			t.Errorf("error = %v, want prefix %q", err, wantPrefix)
		}
	case !errors.Is(err, wantErr):
		t.Errorf("error = %v, want %v", err, wantErr)
	}
	if !slices.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
	if (wantErr != nil || wantPrefix != "") && got != nil {
		t.Errorf("names = %v after an error, want nil", got)
	}
}
