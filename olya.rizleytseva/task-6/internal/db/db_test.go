package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"olya.rizleytseva/task-6/internal/db"
)

var (
	errMockQuery = errors.New("query execution failed")
	errMockIter  = errors.New("row iteration failed")
)

type dbTestCase struct {
	title       string
	prepareMock func(mock sqlmock.Sqlmock)
	expected    []string
	expectErr   bool
	targetErr   error
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockConn, _, err := sqlmock.New()
	require.NoError(t, err)
	defer mockConn.Close()

	repo := db.New(mockConn)
	require.Equal(t, mockConn, repo.DB)
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	cases := []dbTestCase{
		{
			title: "returns list of names",
			prepareMock: func(mock sqlmock.Sqlmock) {
				resultRows := sqlmock.NewRows([]string{"name"}).
					AddRow("Olga").
					AddRow("Ivan").
					AddRow("Olga")
				mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(resultRows)
			},
			expected:  []string{"Olga", "Ivan", "Olga"},
			expectErr: false,
			targetErr: nil,
		},
		{
			title: "returns empty result when no rows",
			prepareMock: func(mock sqlmock.Sqlmock) {
				resultRows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(resultRows)
			},
			expected:  nil,
			expectErr: false,
			targetErr: nil,
		},
		{
			title: "returns error when query fails",
			prepareMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnError(errMockQuery)
			},
			expected:  nil,
			expectErr: true,
			targetErr: errMockQuery,
		},
		{
			title: "returns error when scan fails",
			prepareMock: func(mock sqlmock.Sqlmock) {
				resultRows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(resultRows)
			},
			expected:  nil,
			expectErr: true,
			targetErr: nil,
		},
		{
			title: "returns error on rows iteration error",
			prepareMock: func(mock sqlmock.Sqlmock) {
				resultRows := sqlmock.NewRows([]string{"name"}).
					AddRow("Olga").
					RowError(0, errMockIter)
				mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(resultRows)
			},
			expected:  nil,
			expectErr: true,
			targetErr: errMockIter,
		},
	}

	for _, testCase := range cases {
		tc := testCase
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			mockConn, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mockConn.Close()

			tc.prepareMock(mock)

			repo := db.New(mockConn)
			actual, err := repo.GetNames()

			if tc.expectErr {
				require.Error(t, err)
				require.Nil(t, actual)

				if tc.targetErr != nil {
					require.ErrorIs(t, err, tc.targetErr)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	cases := []dbTestCase{
		{
			title: "returns distinct names",
			prepareMock: func(mock sqlmock.Sqlmock) {
				resultRows := sqlmock.NewRows([]string{"name"}).
					AddRow("Olga").
					AddRow("Maria")
				mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnRows(resultRows)
			},
			expected:  []string{"Olga", "Maria"},
			expectErr: false,
			targetErr: nil,
		},
		{
			title: "returns error when query fails",
			prepareMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnError(errMockQuery)
			},
			expected:  nil,
			expectErr: true,
			targetErr: errMockQuery,
		},
		{
			title: "returns error when scan fails",
			prepareMock: func(mock sqlmock.Sqlmock) {
				resultRows := sqlmock.NewRows([]string{"name"}).AddRow(sql.NullString{String: "", Valid: false})
				mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnRows(resultRows)
			},
			expected:  nil,
			expectErr: true,
			targetErr: nil,
		},
		{
			title: "returns error on rows iteration error",
			prepareMock: func(mock sqlmock.Sqlmock) {
				resultRows := sqlmock.NewRows([]string{"name"}).
					AddRow("Olga").
					RowError(0, errMockIter)
				mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnRows(resultRows)
			},
			expected:  nil,
			expectErr: true,
			targetErr: errMockIter,
		},
	}

	for _, testCase := range cases {
		tc := testCase
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			mockConn, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mockConn.Close()

			tc.prepareMock(mock)

			repo := db.New(mockConn)
			actual, err := repo.GetUniqueNames()

			if tc.expectErr {
				require.Error(t, err)
				require.Nil(t, actual)

				if tc.targetErr != nil {
					require.ErrorIs(t, err, tc.targetErr)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
