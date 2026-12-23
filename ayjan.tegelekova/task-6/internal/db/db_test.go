package db_test

import (
	"errors"
	"reflect"
	"task-6/internal/db"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	colName   = "name"
	nameAlice = "alice"
	nameBob   = "bob"
)

var errBoom = errors.New("boom")

type tableCase struct {
	name      string
	setup     func(sqlmock.Sqlmock)
	call      func(db.DBService) ([]string, error)
	wantNames []string
	wantErr   bool
}

func TestDBService(t *testing.T) {
	t.Parallel()

	queryNames := "SELECT name FROM users"
	queryUnique := "SELECT DISTINCT name FROM users"

	returnRows := func(query string, values ...string) func(sqlmock.Sqlmock) {
		return func(sqlMock sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{colName})

			for _, value := range values {
				rows.AddRow(value)
			}

			sqlMock.ExpectQuery(query).WillReturnRows(rows)
		}
	}

	returnNull := func(query string) func(sqlmock.Sqlmock) {
		return func(sqlMock sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{colName}).AddRow(nil)

			sqlMock.ExpectQuery(query).WillReturnRows(rows)
		}
	}

	returnError := func(sqlMock sqlmock.Sqlmock) {
		sqlMock.ExpectQuery("SELECT").WillReturnError(errBoom)
	}

	returnIterationError := func(query string) func(sqlmock.Sqlmock) {
		return func(sqlMock sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{colName}).
				AddRow(nameAlice).
				AddRow(nameBob).
				RowError(1, errBoom)

			sqlMock.ExpectQuery(query).WillReturnRows(rows)
		}
	}

	testCases := []tableCase{
		{
			name:      "GetNames: success",
			setup:     returnRows(queryNames, nameAlice, nameBob, nameAlice),
			call:      func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantNames: []string{nameAlice, nameBob, nameAlice},
			wantErr:   false,
		},
		{
			name:      "GetUniqueNames: success",
			setup:     returnRows(queryUnique, nameAlice, nameBob, nameAlice),
			call:      func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantNames: []string{nameAlice, nameBob, nameAlice},
			wantErr:   false,
		},
		{
			name:      "GetNames: query error",
			setup:     returnError,
			call:      func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantNames: nil,
			wantErr:   true,
		},
		{
			name:      "GetUniqueNames: query error",
			setup:     returnError,
			call:      func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantNames: nil,
			wantErr:   true,
		},
		{
			name:      "GetNames: scan error",
			setup:     returnNull(queryNames),
			call:      func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantNames: nil,
			wantErr:   true,
		},
		{
			name:      "GetUniqueNames: scan error",
			setup:     returnNull(queryUnique),
			call:      func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantNames: nil,
			wantErr:   true,
		},
		{
			name:      "GetNames: iteration error",
			setup:     returnIterationError(queryNames),
			call:      func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantNames: nil,
			wantErr:   true,
		},
		{
			name:      "GetUniqueNames: iteration error",
			setup:     returnIterationError(queryUnique),
			call:      func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantNames: nil,
			wantErr:   true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, sqlMock, errOpen := sqlmock.New()
			if errOpen != nil {
				t.Fatalf("sqlmock: %v", errOpen)
			}

			t.Cleanup(func() {
				_ = sqlDB.Close()
			})

			testCase.setup(sqlMock)

			service := db.New(sqlDB)
			names, err := testCase.call(service)

			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(names, testCase.wantNames) {
				t.Fatalf("names: got %v, want %v", names, testCase.wantNames)
			}

			errExpect := sqlMock.ExpectationsWereMet()
			if errExpect != nil {
				t.Fatalf("expectations: %v", errExpect)
			}
		})
	}
}
