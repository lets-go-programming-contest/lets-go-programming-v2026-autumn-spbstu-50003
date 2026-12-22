package db_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/ezttmv/task-6/internal/db"
)

var (
	errQuery = errors.New("query failed")
	errRow   = errors.New("row failed")
)

func TestNames(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		get   func(db.DBService) ([]string, error)
	}{
		{"names", "SELECT name FROM users", db.DBService.GetNames},
		{"unique names", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			checkNames(t, method.query, method.get)
		})
	}
}

func checkNames(t *testing.T, query string, get func(db.DBService) ([]string, error)) {
	t.Helper()

	cases := []struct {
		name      string
		setup     func(*sqlmock.ExpectedQuery)
		want      []string
		wantError bool
		cause     error
	}{
		{
			name: "names returned",
			setup: func(query *sqlmock.ExpectedQuery) {
				query.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Ivan")).RowsWillBeClosed()
			},
			want: []string{"Anna", "Ivan"},
		},
		{
			name: "empty result",
			setup: func(query *sqlmock.ExpectedQuery) {
				query.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()
			},
		},
		{
			name: "query error",
			setup: func(query *sqlmock.ExpectedQuery) {
				query.WillReturnError(errQuery)
			},
			wantError: true,
			cause:     errQuery,
		},
		{
			name: "scan error",
			setup: func(query *sqlmock.ExpectedQuery) {
				query.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil)).RowsWillBeClosed()
			},
			wantError: true,
		},
		{
			name: "iteration error",
			setup: func(query *sqlmock.ExpectedQuery) {
				query.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Anna").RowError(0, errRow)).RowsWillBeClosed()
			},
			wantError: true,
			cause:     errRow,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			connection, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() {
				mock.ExpectClose()

				if err := connection.Close(); err != nil {
					t.Error(err)
				}

				if err := mock.ExpectationsWereMet(); err != nil {
					t.Error(err)
				}
			})

			testCase.setup(mock.ExpectQuery(query))

			names, err := get(db.New(connection))

			if (err != nil) != testCase.wantError {
				t.Fatalf("error = %v, want error %t", err, testCase.wantError)
			}

			if testCase.cause != nil && !errors.Is(err, testCase.cause) {
				t.Errorf("error = %v, want cause %v", err, testCase.cause)
			}

			if !reflect.DeepEqual(names, testCase.want) {
				t.Errorf("names = %v, want %v", names, testCase.want)
			}
		})
	}
}
