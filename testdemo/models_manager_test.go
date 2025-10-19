package testdemo

import (
	"errors"
	"testing"
)

func Test_Store_All_Errors(t *testing.T) {
	t.Parallel()

	table_name := "users"
	noData := &Store{}
	storeWithNoTable := &Store{data: data{}}
	storeWithUsersTable := &Store{
		data: data{
			"users": Models{
				Name:  "Model A",
				Price: 100.0,
			},
		},
	}

	_, err := noData.All(table_name)
	if err == nil {
		t.Fatalf("expected error for no data, got nil")
	}

	_, err = storeWithNoTable.All(table_name)
	if err == nil {
		t.Fatalf("expected error for table not found, got nil")
	}

	models, err := storeWithUsersTable.All(table_name)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if models.Name != "Model A" || models.Price != 100.0 {
		t.Fatalf("unexpected model data: %v", models)
	}

}

func Test_Store_All_Errors_Assist_Func(t *testing.T) {
	// 使用 辅助函数 重构测试
	t.Parallel()

	table_name := "users"
	noData := &Store{}
	storeWithNoTable := &Store{data: data{}}
	storeWithUsersTable := &Store{
		data: data{
			"users": Models{
				Name:  "Model A",
				Price: 100.0,
			},
		},
	}

	tcs := []struct {
		name  string
		store *Store
		// expectErrType indicates which sentinel/type we expect. Use
		// errors.Is for ErrNoData and errors.As for ErrTableNotFound.
		expectErr error
	}{
		{
			name:  "no data",
			store: noData,
			// compare against sentinel ErrNoData using errors.Is
			expectErr: ErrNoData,
		},
		{
			name:  "table not found",
			store: storeWithNoTable,
			// we'll assert the error is of type ErrTableNotFound using errors.As
			expectErr: ErrTableNotFound{},
		},
		{
			name:      "data found",
			store:     storeWithUsersTable,
			expectErr: nil,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.store.All(table_name)

			// if expectErr is nil, we expect no error
			if tc.expectErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}

			// If expected is the sentinel ErrNoData, use errors.Is
			if errors.Is(err, ErrNoData) && tc.expectErr == ErrNoData {
				return
			}

			// If expected is ErrTableNotFound type, use errors.As to check type
			var gotTableErr ErrTableNotFound
			if errors.As(err, &gotTableErr) {
				// optional: check the table name matches
				if gotTableErr.Table != table_name {
					t.Fatalf("expected table %s in error, got %s", table_name, gotTableErr.Table)
				}
				return
			}

			t.Fatalf("unexpected error: %v", err)

		})
	}
}



func noDataFunc(t testing.TB) *Store {
	t.Helper()
	return &Store{}
}

func storeWithNoTableFunc(t testing.TB) *Store {
	t.Helper()
	return &Store{data: data{}}
}

func storeWithUsersTableFunc(t testing.TB) *Store {
	t.Helper()

	// Define Users as a slice of maps
	type Users []map[string]interface{}

	users := Users{
		{	"id":1, "name":"Alice"},
		{	"id":2, "name":"Charlie"},
	}

	t.Cleanup(func() {
		t.Log("cleaing up users", users)
	})

	return &Store{
		data: data{
			"users": Models{
				Name:  "Model A",
				Price: 100.0,
			},
		},
	}

}

func Test_Store_All_Errors_Assist_Func_TB(t *testing.T) {
	// 使用 辅助函数 重构测试
	t.Parallel()

	table_name := "users"
	tcs := []struct {
		name  string
		store *Store
		// expectErrType indicates which sentinel/type we expect. Use
		// errors.Is for ErrNoData and errors.As for ErrTableNotFound.
		expectErr error
	}{
		{
			name:  "no data",
			store: noDataFunc(t),
			// compare against sentinel ErrNoData using errors.Is
			expectErr: ErrNoData,
		},
		{
			name:  "table not found",
			store: storeWithNoTableFunc(t),
			// we'll assert the error is of type ErrTableNotFound using errors.As
			expectErr: ErrTableNotFound{},
		},
		{
			name:      "data found",
			store:     storeWithUsersTableFunc(t),
			expectErr: nil,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.store.All(table_name)

			// if expectErr is nil, we expect no error
			if tc.expectErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}

			// If expected is the sentinel ErrNoData, use errors.Is
			if errors.Is(err, ErrNoData) && tc.expectErr == ErrNoData {
				return
			}

			// If expected is ErrTableNotFound type, use errors.As to check type
			var gotTableErr ErrTableNotFound
			if errors.As(err, &gotTableErr) {
				// optional: check the table name matches
				if gotTableErr.Table != table_name {
					t.Fatalf("expected table %s in error, got %s", table_name, gotTableErr.Table)
				}
				return
			}

			t.Fatalf("unexpected error: %v", err)

		})
	}
}