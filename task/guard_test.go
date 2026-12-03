package task

import (
	"testing"
	"time"

	taskCatalog "github.com/mo7amed4522/tayara_api/task/catalog"
	"gorm.io/gorm"
)

// A panicking task must be contained: the guard recovers and returns an error instead of letting
// the panic take the process down.
func TestGuardRecoversPanic(t *testing.T) {
	err := guard("test_panic", "task:test_panic", time.Second, func(*gorm.DB) error {
		panic("boom")
	})(&gorm.DB{})
	if err == nil {
		t.Fatal("expected the guard to convert the panic into an error")
	}
}

// A task must skip cleanly when the database is not initialized.
func TestGuardSkipsWithoutDB(t *testing.T) {
	called := false
	err := guard("test_nodb", "task:test_nodb", time.Second, func(*gorm.DB) error {
		called = true
		return nil
	})(nil)
	if err != nil || called {
		t.Fatalf("expected clean skip, err=%v called=%v", err, called)
	}
}

// Every catalog entry must have a handler and vice versa, so the scheduler and the admin registry
// can never advertise a task that cannot run.
func TestCatalogAndHandlersMatch(t *testing.T) {
	handlers := Handlers()
	for _, job := range taskCatalog.Jobs() {
		if _, ok := handlers[job.Key]; !ok {
			t.Errorf("catalog job %q has no handler", job.Key)
		}
	}
	for key := range handlers {
		if _, ok := taskCatalog.Find(key); !ok {
			t.Errorf("handler %q has no catalog entry", key)
		}
	}
}
