package delivery

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/lib/pq"
)

func TestClassifyPersistenceError(t *testing.T) {
	for _, test := range []struct {
		name      string
		err       error
		permanent bool
	}{
		{"nil", nil, false},
		{"already invalid", ErrInvalidSubmission, true},
		{"missing sender or channel", &pq.Error{Code: "23503", Table: "messages"}, true},
		{"recipient deleted during backlog creation", &pq.Error{Code: "23503", Table: "undelivered_messages"}, false},
		{"database connection", errors.New("connection refused"), false},
		{"transaction serialization", &pq.Error{Code: "40001"}, false},
		{"cancelled transaction", context.Canceled, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := ClassifyPersistenceError(test.err)
			if errors.Is(got, ErrInvalidSubmission) != test.permanent {
				t.Fatalf("permanent = %t (err=%v); want %t", errors.Is(got, ErrInvalidSubmission), got, test.permanent)
			}
		})
	}

	if err := existenceError("sender", sql.ErrNoRows); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("sql.ErrNoRows was not permanent: %v", err)
	}
	dbDown := errors.New("db down")
	if err := existenceError("sender", dbDown); !errors.Is(err, dbDown) || errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("transient existenceError misclassified: %v", err)
	}
}
