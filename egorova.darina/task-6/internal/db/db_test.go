package db_test

import (
	"database/sql/driver"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	YOUR_MODULE/internal/db
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
	errScan  = errors.New("scan failed")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		queryErr error
		rowsErr  error
		scanNil  bool
		values   []driver.Value
		want     []string
	}{
		{
			name:   "success",
			values: []driver.Value{"Ivan", "Gena228"},
			want:   []string{"Ivan", "Gena228"},
		},
		{
			name:   "empty table",
			values: []driver.Value{},
			want:   nil,
		},
		{
			name:     "query error",
			queryErr: errQuery,
		},
		{
			name:    "scan error",
			values:  []driver.Value{nil},
			scanNil: true,
		},
		{
			name:    "rows error",
			rowsErr: errRows,
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			expectation := mock.ExpectQuery("SELECT name FROM users")

			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				rows := sqlmock.NewRows([]string{"name"})

				for _, v := range tc.values {
					rows.AddRow(v)
				}

				switch {
				case tc.scanNil:
					rows.RowError(0, errScan)
				case tc.rowsErr != nil:
					rows.RowError(len(tc.values), errRows)
				}

				expectation.WillReturnRows(rows)
			}

			dbService := db.New(mockDB)
			got, err := dbService.GetNames()

			switch {
			case tc.queryErr != nil:
				require.ErrorIs(t, err, tc.queryErr)
			case tc.rowsErr != nil:
				require.ErrorIs(t, err, tc.rowsErr)
			case tc.scanNil:
				require.Error(t, err)
				require.Nil(t, got)
			default:
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		queryErr error
		rowsErr  error
		scanNil  bool
		values   []driver.Value
		want     []string
	}{
		{
			name:   "success with distinct",
			values: []driver.Value{"Ivan", "Ivan", "Gena228"},
			want:   []string{"Ivan", "Ivan", "Gena228"},
		},
		{
			name:   "empty table",
			values: []driver.Value{},
			want:   nil,
		},
		{
			name:     "query error",
			queryErr: errQuery,
		},
		{
			name:    "scan error",
			values:  []driver.Value{nil},
			scanNil: true,
		},
		{
			name:    "rows error",
			rowsErr: errRows,
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			expectation := mock.ExpectQuery("SELECT DISTINCT name FROM users")

			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				rows := sqlmock.NewRows([]string{"name"})

				for _, v := range tc.values {
					rows.AddRow(v)
				}

				switch {
				case tc.scanNil:
					rows.RowError(0, errScan)
				case tc.rowsErr != nil:
					rows.RowError(len(tc.values), errRows)
				}

				expectation.WillReturnRows(rows)
			}

			dbService := db.New(mockDB)
			got, err := dbService.GetUniqueNames()

			switch {
			case tc.queryErr != nil:
				require.ErrorIs(t, err, tc.queryErr)
			case tc.rowsErr != nil:
				require.ErrorIs(t, err, tc.rowsErr)
			case tc.scanNil:
				require.Error(t, err)
				require.Nil(t, got)
			default:
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}

