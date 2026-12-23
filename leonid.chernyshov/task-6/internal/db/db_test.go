package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	myDb "leonid.chernyshov/task-6/internal/db"
)

var (
	errQuery = errors.New("query error")
	errRows  = errors.New("rows error")
)

type dbTestCase struct {
	name     string
	queryErr error
	rows     *sqlmock.Rows
	expected []string
}

func dbTestCases() []dbTestCase {
	return []dbTestCase{
		{name: "success", rows: mockRows([]string{"Ivan", "Petr"}), expected: []string{"Ivan", "Petr"}},
		{name: "query error", queryErr: errQuery},
		{name: "scan error", rows: sqlmock.NewRows([]string{"name"}).AddRow(nil)},
		{name: "rows error", rows: mockRows([]string{"Ivan"}).RowError(0, errRows)},
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range dbTestCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() {
				_ = mockDB.Close()
			}()

			expectation := mock.ExpectQuery("SELECT name FROM users")
			if testCase.queryErr != nil {
				expectation.WillReturnError(testCase.queryErr)
			} else {
				expectation.WillReturnRows(testCase.rows)
			}

			service := myDb.New(mockDB)
			result, err := service.GetNames()

			switch {
			case testCase.queryErr != nil:
				require.ErrorIs(t, err, testCase.queryErr)
				require.Nil(t, result)
			case testCase.expected != nil:
				require.NoError(t, err)
				require.Equal(t, testCase.expected, result)
			default:
				require.Error(t, err)
				require.Nil(t, result)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range dbTestCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() {
				_ = mockDB.Close()
			}()

			expectation := mock.ExpectQuery("SELECT DISTINCT name FROM users")
			if testCase.queryErr != nil {
				expectation.WillReturnError(testCase.queryErr)
			} else {
				expectation.WillReturnRows(testCase.rows)
			}

			service := myDb.New(mockDB)
			result, err := service.GetUniqueNames()

			switch {
			case testCase.queryErr != nil:
				require.ErrorIs(t, err, testCase.queryErr)
				require.Nil(t, result)
			case testCase.expected != nil:
				require.NoError(t, err)
				require.Equal(t, testCase.expected, result)
			default:
				require.Error(t, err)
				require.Nil(t, result)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func mockRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}
