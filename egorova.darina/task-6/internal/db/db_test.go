package db

import (
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type dbTestCase struct {
	name     string
	rows     []driver.Value
	queryErr error
	rowsErr  error
	want     []string
	wantErr  string
}

func TestGetNames(t *testing.T) {
	query := "SELECT name FROM users"
	testCases := []dbTestCase{
		{
			name: "success",
			rows: []driver.Value{"Ivan", "Gena228"},
			want: []string{"Ivan", "Gena228"},
		},
		{
			name: "empty table",
			rows: []driver.Value{},
			want: nil,
		},
		{
			name:     "query error",
			queryErr: errors.New("boom"),
			wantErr:  "db query",
		},
		{
			name:    "scan error",
			rows:    []driver.Value{nil}, // NULL в колонку name -> ошибка Scan
			wantErr: "rows scanning",
		},
		{
			name:    "rows error",
			rows:    []driver.Value{"Ivan"},
			rowsErr: errors.New("iteration failed"),
			wantErr: "rows error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dbConn, mock, err := sqlmock.New()
			require.NoError(t, err)

			if tc.queryErr != nil {
				mock.ExpectQuery(query).WillReturnError(tc.queryErr)
			} else {
				sqlRows := sqlmock.NewRows([]string{"name"})
				for _, v := range tc.rows {
					sqlRows.AddRow(v)
				}
				mock.ExpectQuery(query).WillReturnRows(sqlRows)
				if tc.rowsErr != nil {
					sqlRows.RowError(0, tc.rowsErr)
				}
			}

			service := DBService{DB: dbConn}
			got, err := service.GetNames()

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	query := "SELECT DISTINCT name FROM users"
	testCases := []dbTestCase{
		{
			name: "success",
			rows: []driver.Value{"Ivan", "Ivan", "Gena228"},
			want: []string{"Ivan", "Gena228"},
		},
		{
			name: "empty table",
			rows: []driver.Value{},
			want: nil,
		},
		{
			name:     "query error",
			queryErr: errors.New("boom"),
			wantErr:  "db query",
		},
		{
			name:    "scan error",
			rows:    []driver.Value{nil},
			wantErr: "rows scanning",
		},
		{
			name:    "rows error",
			rows:    []driver.Value{"Ivan"},
			rowsErr: errors.New("iteration failed"),
			wantErr: "rows error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dbConn, mock, err := sqlmock.New()
			require.NoError(t, err)

			if tc.queryErr != nil {
				mock.ExpectQuery(query).WillReturnError(tc.queryErr)
			} else {
				sqlRows := sqlmock.NewRows([]string{"name"})
				for _, v := range tc.rows {
					sqlRows.AddRow(v)
				}
				mock.ExpectQuery(query).WillReturnRows(sqlRows)
				if tc.rowsErr != nil {
					sqlRows.RowError(0, tc.rowsErr)
				}
			}

			service := DBService{DB: dbConn}
			got, err := service.GetUniqueNames()

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
