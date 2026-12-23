package db_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"task-6/internal/db"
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
			rows := sqlmock.NewRows([]string{"name"})

			for _, value := range values {
				rows.AddRow(value)
			}

			sqlMock.ExpectQuery(query).WillReturnRows(rows)
		}
	}

	returnNull := func(query string) func(sqlmock.Sqlmock) {
		return func(sqlMock sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)

			sqlMock.ExpectQuery(query).WillReturnRows(rows)
		}
	}

	returnError := func(sqlMock sqlmock.Sqlmock) {
		sqlMock.ExpectQuery("SELECT").WillReturnError(errBoom)
	}

	returnIterationError := func(query string) func(sqlmock.Sqlmock) {
		return func(sqlMock sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow("alice").
				AddRow("bob").
				RowError(1, errBoom)

			sqlMock.ExpectQuery(query).WillReturnRows(rows)
		}
	}

	testCases := []tableCase{
		{
			name:      "GetNames: success",
			setup:     returnRows(queryNames, "alice", "bob", "alice"),
			call:      func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantNames: []string{"alice", "bob", "alice"},
		},
		{
			name:      "GetUniqueNames: success",
			setup:     returnRows(queryUnique, "alice", "bob", "alice"),
			call:      func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantNames: []string{"alice", "bob", "alice"},
		},
		{
			name:    "GetNames: query error",
			setup:   returnError,
			call:    func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantErr: true,
		},
		{
			name:    "GetUniqueNames: query error",
			setup:   returnError,
			call:    func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantErr: true,
		},
		{
			name:    "GetNames: scan error",
			setup:   returnNull(queryNames),
			call:    func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantErr: true,
		},
		{
			name:    "GetUniqueNames: scan error",
			setup:   returnNull(queryUnique),
			call:    func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantErr: true,
		},
		{
			name:    "GetNames: iteration error",
			setup:   returnIterationError(queryNames),
			call:    func(service db.DBService) ([]string, error) { return service.GetNames() },
			wantErr: true,
		},
		{
			name:    "GetUniqueNames: iteration error",
			setup:   returnIterationError(queryUnique),
			call:    func(service db.DBService) ([]string, error) { return service.GetUniqueNames() },
			wantErr: true,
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

			if errExpect := sqlMock.ExpectationsWereMet(); errExpect != nil {
				t.Fatalf("expectations: %v", errExpect)
			}
		})
	}
}
