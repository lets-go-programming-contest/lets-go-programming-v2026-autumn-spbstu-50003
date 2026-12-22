package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"task-6/internal/db"
)

var (
	errQuery = errors.New("query error")
	errRows  = errors.New("rows error")
)

type dbTestCase struct {
	name        string
	setupMock   func(mock sqlmock.Sqlmock)
	expected    []string
	expectedErr error
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	query := "SELECT name FROM users"

	testCases := []dbTestCase{
		{
			name: "success",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Gena228")
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:    []string{"Ivan", "Gena228"},
			expectedErr: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(errQuery)
			},
			expected:    nil,
			expectedErr: errQuery,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: nil,
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					RowError(0, errRows)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: errRows,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mockDB.Close()

			service := db.New(mockDB)
			testCase.setupMock(mock)

			names, err := service.GetNames()

			switch {
			case testCase.expectedErr != nil:
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, names)
			case testCase.name == "scan error":
				require.Error(t, err)
				require.Nil(t, names)
			default:
				require.NoError(t, err)
				require.Equal(t, testCase.expected, names)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	query := "SELECT DISTINCT name FROM users"

	testCases := []dbTestCase{
		{
			name: "success",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Maria")
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:    []string{"Ivan", "Maria"},
			expectedErr: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(errQuery)
			},
			expected:    nil,
			expectedErr: errQuery,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: nil,
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					RowError(0, errRows)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: errRows,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mockDB.Close()

			service := db.New(mockDB)
			testCase.setupMock(mock)

			names, err := service.GetUniqueNames()

			switch {
			case testCase.expectedErr != nil:
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, names)
			case testCase.name == "scan error":
				require.Error(t, err)
				require.Nil(t, names)
			default:
				require.NoError(t, err)
				require.Equal(t, testCase.expected, names)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
