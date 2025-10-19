package testdemo

import (
	"errors"
	"fmt"
	"time"
)

// data is a convenient alias for the in-memory storage map.
type data map[string]Models

// Store holds application data.
type Store struct {
	data data
}

// Models represents a single model entry. Fields can be expanded later.
type Models struct {
	Name  string
	Price float64
}


// func ErrNoData(table string) error {
// 	return fmt.Errorf("no data available for table %s", table)
// }

var ErrNoData = errors.New("no data available")
func ErrNoDataFor(table string) error {
	// wrap sentinel so callers can use errors.Is(err, ErrNoData)
	return fmt.Errorf("%w for table %s", ErrNoData, table)
}

type ErrTableNotFound struct {
	Table      string
	OccurredAt time.Time
}

func (e ErrTableNotFound) Error() string {
	return fmt.Sprintf("table %s not found at %v", e.Table, e.OccurredAt)
}

func (s *Store) All(table_name string) (Models, error) {
	db := s.data

	if db == nil {
		// return zero value for Models and an error
		return Models{}, ErrNoDataFor(table_name)
	}

	mods, ok := db[table_name]
	if !ok {
		// return Models{}, ErrNoData(table_name)
		return Models{}, ErrTableNotFound{
			Table:      table_name,
			OccurredAt: time.Now(),
		}
	}

	return mods, nil

}
