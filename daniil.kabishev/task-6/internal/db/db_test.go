package db_test

import (
	"database/sql"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/daniilkabisev/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	selectNamesQuery       = "SELECT name FROM users"
	selectUniqueNamesQuery = "SELECT DISTINCT name FROM users"
	nameColumn             = "name"

	sampleNameFirst  = "Alice"
	sampleNameSecond = "Bob"

	errMsgDBQuery      = "db query"
	errMsgRowsScanning = "rows scanning"
	errMsgRowsError    = "rows error"

	firstRowIdx = 0
)

type dbTestCase struct {
	name          string
	setupMock     func(mock sqlmock.Sqlmock)
	expectedNames []string
	expectedErr   error
	errSubstr     string
}

func setupDBService(t *testing.T) (db.DBService, sqlmock.Sqlmock) {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = mockDB.Close()
	})

	return db.New(mockDB), mock
}

func runDBTestCases(
	t *testing.T,
	cases []dbTestCase,
	invoke func(service db.DBService) ([]string, error),
) {
	t.Helper()

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			service, mock := setupDBService(t)
			testCase.setupMock(mock)

			names, err := invoke(service)

			if testCase.errSubstr != "" {
				require.ErrorContains(t, err, testCase.errSubstr)

				if testCase.expectedErr != nil {
					require.ErrorIs(t, err, testCase.expectedErr)
				}

				require.Nil(t, names)
				require.NoError(t, mock.ExpectationsWereMet())

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedNames, names)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	expectedQuery := regexp.QuoteMeta(selectNamesQuery)

	cases := []dbTestCase{
		{
			name: "returns all names from rows",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).
					AddRow(sampleNameFirst).
					AddRow(sampleNameSecond).
					AddRow(sampleNameFirst)
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			expectedNames: []string{sampleNameFirst, sampleNameSecond, sampleNameFirst},
		},
		{
			name: "returns nil slice for empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn})
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			expectedNames: nil,
		},
		{
			name: "returns wrapped error when query fails",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(expectedQuery).WillReturnError(sql.ErrConnDone)
			},
			expectedErr: sql.ErrConnDone,
			errSubstr:   errMsgDBQuery,
		},
		{
			name: "returns wrapped error when row scan fails",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			errSubstr: errMsgRowsScanning,
		},
		{
			name: "returns wrapped error on rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).
					AddRow(sampleNameFirst).
					RowError(firstRowIdx, sql.ErrTxDone)
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			expectedErr: sql.ErrTxDone,
			errSubstr:   errMsgRowsError,
		},
	}

	runDBTestCases(t, cases, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	expectedQuery := regexp.QuoteMeta(selectUniqueNamesQuery)

	cases := []dbTestCase{
		{
			name: "returns distinct names from rows",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).
					AddRow(sampleNameFirst).
					AddRow(sampleNameSecond)
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			expectedNames: []string{sampleNameFirst, sampleNameSecond},
		},
		{
			name: "returns nil slice for empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn})
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			expectedNames: nil,
		},
		{
			name: "returns wrapped error when query fails",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(expectedQuery).WillReturnError(sql.ErrConnDone)
			},
			expectedErr: sql.ErrConnDone,
			errSubstr:   errMsgDBQuery,
		},
		{
			name: "returns wrapped error when row scan fails",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			errSubstr: errMsgRowsScanning,
		},
		{
			name: "returns wrapped error on rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).
					AddRow(sampleNameFirst).
					RowError(firstRowIdx, sql.ErrTxDone)
				mock.ExpectQuery(expectedQuery).WillReturnRows(rows)
			},
			expectedErr: sql.ErrTxDone,
			errSubstr:   errMsgRowsError,
		},
	}

	runDBTestCases(t, cases, db.DBService.GetUniqueNames)
}
