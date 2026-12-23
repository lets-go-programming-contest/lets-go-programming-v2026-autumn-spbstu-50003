package db_test

import (
	"database/sql"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	dbservice "github.com/a-sik/task-6/internal/db"
)

var (
	errDBQuery = errors.New("query error")
	errDBRows  = errors.New("rows error")
)

type sqlMock struct {
	database *sql.DB
	mock     sqlmock.Sqlmock
}

func newSQLMock(t *testing.T) *sqlMock {
	t.Helper()

	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock creation error: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("database close error: %v", err)
		}
	})

	return &sqlMock{
		database: database,
		mock:     mock,
	}
}

func checkExpectations(t *testing.T, mock *sqlMock) {
	t.Helper()

	if err := mock.mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func testDBSuccess(
	t *testing.T,
	query string,
	method func(dbservice.DBService) ([]string, error),
) {
	t.Helper()

	mock := newSQLMock(t)

	mock.mock.ExpectQuery(regexp.QuoteMeta(query)).
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				AddRow("Bob"),
		)

	got, err := method(dbservice.New(mock.database))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"Alice", "Bob"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	checkExpectations(t, mock)
}

func testDBEmpty(
	t *testing.T,
	query string,
	method func(dbservice.DBService) ([]string, error),
) {
	t.Helper()

	mock := newSQLMock(t)

	mock.mock.ExpectQuery(regexp.QuoteMeta(query)).
		WillReturnRows(sqlmock.NewRows([]string{"name"}))

	got, err := method(dbservice.New(mock.database))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("expected empty result, got %v", got)
	}

	checkExpectations(t, mock)
}

func testDBQueryError(
	t *testing.T,
	query string,
	method func(dbservice.DBService) ([]string, error),
) {
	t.Helper()

	mock := newSQLMock(t)

	mock.mock.ExpectQuery(regexp.QuoteMeta(query)).
		WillReturnError(errDBQuery)

	got, err := method(dbservice.New(mock.database))
	if !errors.Is(err, errDBQuery) {
		t.Fatalf("got error %v, want %v", err, errDBQuery)
	}

	if got != nil {
		t.Fatalf("expected nil, got %v", got)
	}

	checkExpectations(t, mock)
}

func testDBScanError(
	t *testing.T,
	query string,
	method func(dbservice.DBService) ([]string, error),
) {
	t.Helper()

	mock := newSQLMock(t)

	mock.mock.ExpectQuery(regexp.QuoteMeta(query)).
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).AddRow(nil),
		)

	got, err := method(dbservice.New(mock.database))
	if err == nil {
		t.Fatal("expected scan error")
	}

	if !strings.Contains(err.Error(), "rows scanning") {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != nil {
		t.Fatalf("expected nil, got %v", got)
	}

	checkExpectations(t, mock)
}

func testDBRowsError(
	t *testing.T,
	query string,
	method func(dbservice.DBService) ([]string, error),
) {
	t.Helper()

	mock := newSQLMock(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Alice").
		AddRow("Bob").
		RowError(1, errDBRows)

	mock.mock.ExpectQuery(regexp.QuoteMeta(query)).
		WillReturnRows(rows)

	got, err := method(dbservice.New(mock.database))
	if !errors.Is(err, errDBRows) {
		t.Fatalf("got error %v, want %v", err, errDBRows)
	}

	if got != nil {
		t.Fatalf("expected nil, got %v", got)
	}

	checkExpectations(t, mock)
}

func testDBMethod(
	t *testing.T,
	query string,
	method func(dbservice.DBService) ([]string, error),
) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		testDBSuccess(t, query, method)
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()
		testDBEmpty(t, query, method)
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()
		testDBQueryError(t, query, method)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()
		testDBScanError(t, query, method)
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()
		testDBRowsError(t, query, method)
	})
}

func TestNew(t *testing.T) {
	t.Parallel()

	mock := newSQLMock(t)
	service := dbservice.New(mock.database)

	if service.DB != mock.database {
		t.Fatal("database was not assigned")
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testDBMethod(
		t,
		"SELECT name FROM users",
		func(service dbservice.DBService) ([]string, error) {
			return service.GetNames()
		},
	)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testDBMethod(
		t,
		"SELECT DISTINCT name FROM users",
		func(service dbservice.DBService) ([]string, error) {
			return service.GetUniqueNames()
		},
	)
}
