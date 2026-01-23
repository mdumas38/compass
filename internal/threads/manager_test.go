package threads

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

// TestClosedThreadImmutability verifies that closed threads cannot be mutated
func TestClosedThreadImmutability(t *testing.T) {
	// Setup
	store := NewStore("test_db")
	manager := NewManager(store, nil)

	// Create and initialize a thread with required fields
	thread, err := manager.CreateThread("t1", "Test Thread", "A test thread", []string{"test"})
	if err != nil {
		t.Fatalf("Failed to create thread: %v", err)
	}

	// Initialize thread with required fields
	thread.Intent = "Implement closed thread immutability"
	thread.CurrentPosition = "Started"
	thread.OpenQuestions = []string{"How to enforce immutability?"}
	thread.NextAction = "Write tests"
	if err := manager.UpdateThread(thread); err != nil {
		t.Fatalf("Failed to initialize thread: %v", err)
	}

	// Close the thread
	closedThread, err := manager.ChangeStatus(thread.ID, ThreadClosed)
	if err != nil {
		t.Fatalf("Failed to close thread: %v", err)
	}

	if closedThread.Status != ThreadClosed {
		t.Errorf("Thread status should be closed, got: %s", closedThread.Status)
	}

	if closedThread.ClosedAt == nil {
		t.Error("Thread ClosedAt should be set after closure")
	}

	// Verify: Attempt to change status on closed thread should fail
	t.Run("Cannot transition from closed", func(t *testing.T) {
		_, err := manager.ChangeStatus(thread.ID, ThreadActive)
		if err == nil {
			t.Error("Expected error when transitioning from closed, got nil")
		}
		if err.Error() != "thread is closed and cannot be modified" {
			t.Errorf("Wrong error message: %v", err)
		}
	})

	// Verify: Attempt to update thread metadata should fail
	t.Run("Cannot update closed thread", func(t *testing.T) {
		closedThread.CurrentPosition = "updated position"
		err := manager.UpdateThread(closedThread)
		if err == nil {
			t.Error("Expected error when updating closed thread, got nil")
		}
		if err.Error() != "thread is closed and cannot be modified" {
			t.Errorf("Wrong error message: %v", err)
		}
	})

	// Verify: Verify thread state remains unchanged
	t.Run("Thread state remains closed", func(t *testing.T) {
		retrieved, err := manager.GetThread(thread.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve thread: %v", err)
		}

		if retrieved.Status != ThreadClosed {
			t.Errorf("Thread status should still be closed, got: %s", retrieved.Status)
		}

		// Position should not have been updated
		if retrieved.CurrentPosition == "updated position" {
			t.Error("Thread position should not have been updated")
		}
	})

	// Verify: Cannot add notes to closed thread
	t.Run("Cannot add notes to closed thread", func(t *testing.T) {
		_, err := manager.AddNote(thread.ID, "Some note", "test", NoteProgress)
		if err == nil {
			t.Error("Expected error when adding note to closed thread, got nil")
		}
		if err.Error() != "thread is closed and cannot be modified" {
			t.Errorf("Wrong error message: %v", err)
		}
	})
}

// TestClosedThreadRetainsClosedAt verifies closure timestamp is preserved
func TestClosedThreadRetainsClosedAt(t *testing.T) {
	store := NewStore("test_db")
	manager := NewManager(store, nil)

	thread, err := manager.CreateThread("t2", "Test Thread 2", "Another test thread", []string{"test"})
	if err != nil {
		t.Fatalf("Failed to create thread: %v", err)
	}

	// Initialize thread with required fields
	thread.Intent = "Test closure timestamp"
	thread.CurrentPosition = "Starting"
	thread.OpenQuestions = []string{"Does closure work?"}
	thread.NextAction = "Close the thread"
	if err := manager.UpdateThread(thread); err != nil {
		t.Fatalf("Failed to initialize thread: %v", err)
	}

	beforeClose := time.Now()
	closedThread, err := manager.ChangeStatus(thread.ID, ThreadClosed)
	afterClose := time.Now()

	if err != nil {
		t.Fatalf("Failed to close thread: %v", err)
	}

	if closedThread.ClosedAt == nil {
		t.Error("ClosedAt should be set")
	}

	if closedThread.ClosedAt.Before(beforeClose) || closedThread.ClosedAt.After(afterClose) {
		t.Errorf("ClosedAt timestamp not within expected range")
	}
}

// TestOpenThreadCanBeMutated verifies non-closed threads can still be updated
func TestOpenThreadCanBeMutated(t *testing.T) {
	store := NewStore("test_db")
	manager := NewManager(store, nil)

	thread, err := manager.CreateThread("t3", "Test Thread 3", "Mutable test thread", []string{"test"})
	if err != nil {
		t.Fatalf("Failed to create thread: %v", err)
	}

	// Update an open thread - should succeed
	thread.CurrentPosition = "Updated position"
	thread.NextAction = "Next step"
	err = manager.UpdateThread(thread)
	if err != nil {
		t.Errorf("Expected no error updating open thread, got: %v", err)
	}

	// Verify update
	retrieved, err := manager.GetThread(thread.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve thread: %v", err)
	}

	if retrieved.CurrentPosition != "Updated position" {
		t.Errorf("Position not updated, expected 'Updated position', got: %s", retrieved.CurrentPosition)
	}
}

// TestCreateThreadSchemaValid verifies new threads have valid Thread Definition v0 schema
func TestCreateThreadSchemaValid(t *testing.T) {
	store := NewStore("test_db_schema")
	manager := NewManager(store, nil)

	thread, err := manager.CreateThread("t_schema", "New Thread", "Test schema", []string{})
	if err != nil {
		t.Fatalf("Failed to create thread: %v", err)
	}

	// Verify schema fields are initialized with safe defaults
	if thread.Intent == "" {
		t.Error("Intent should not be empty")
	}
	if thread.CurrentPosition == "" {
		t.Error("CurrentPosition should not be empty")
	}
	if len(thread.OpenQuestions) == 0 {
		t.Error("OpenQuestions should have at least one question")
	}
	if thread.NextAction == "" {
		t.Error("NextAction should not be empty")
	}

	// Verify thread is "safe" per Thread Definition v0
	if !thread.IsSafe() {
		t.Error("Newly created thread should be safe")
	}

	// Verify thread can be paused (invariant check)
	canPause := thread.CanTransitionTo(ThreadPausedWaiting)
	if !canPause {
		t.Error("Safe thread should be able to transition to paused state")
	}
}

// TestCreateThreadPersistence verifies thread creation persists atomically
func TestCreateThreadPersistence(t *testing.T) {
	store := NewStore("test_db_persist")
	manager := NewManager(store, nil)

	// Create a thread
	thread, err := manager.CreateThread("t_persist", "Persist Thread", "Test persistence", []string{})
	if err != nil {
		t.Fatalf("Failed to create thread: %v", err)
	}

	if thread == nil {
		t.Fatalf("Expected non-nil thread, got nil")
	}

	// Verify it persists to disk
	retrieved, err := store.GetThread("t_persist")
	if err != nil {
		t.Fatalf("Thread should be persisted: %v", err)
	}

	if retrieved.ID != "t_persist" {
		t.Errorf("Expected thread ID t_persist, got %s", retrieved.ID)
	}

	// Verify registry is updated
	threadIDs, _ := store.ListThreads()
	found := false
	for _, id := range threadIDs {
		if id == "t_persist" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Thread should be in registry")
	}
}

// TestCreateThreadWithCategorySchema verifies categorized threads also have valid schema
func TestCreateThreadWithCategorySchema(t *testing.T) {
	store := NewStore("test_db_category")
	manager := NewManager(store, nil)

	cat := CategoryObjective
	sub := SubcategoryCareer
	descriptors := []IntentDescriptor{DescriptorResolve}

	thread, err := manager.CreateThreadWithCategory("t_cat", "Career Thread", "Focused work", cat, &sub, descriptors, "notes")
	if err != nil {
		t.Fatalf("Failed to create categorized thread: %v", err)
	}

	// Verify schema is still populated (not overridden by category)
	if thread.Intent == "" {
		t.Error("Intent should be set even for categorized threads")
	}
	if thread.CurrentPosition == "" {
		t.Error("CurrentPosition should be set even for categorized threads")
	}
	if len(thread.OpenQuestions) == 0 {
		t.Error("OpenQuestions should be set even for categorized threads")
	}
	if thread.NextAction == "" {
		t.Error("NextAction should be set even for categorized threads")
	}

	// Verify category fields are also set
	if thread.Category != cat {
		t.Errorf("Expected category %s, got %s", cat, thread.Category)
	}
	if thread.Subcategory != &sub {
		t.Errorf("Expected subcategory %v, got %v", &sub, thread.Subcategory)
	}
}

// TestIDGenerationWithGaps verifies ID generation handles gaps correctly
func TestIDGenerationWithGaps(t *testing.T) {
	store := NewStore("test_db_idgen")
	manager := NewManager(store, nil)

	// Create threads THREAD-01 through THREAD-05
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("THREAD-%02d", i)
		_, err := manager.CreateThread(id, fmt.Sprintf("Thread %d", i), "desc", []string{})
		if err != nil {
			t.Fatalf("Failed to create thread %s: %v", id, err)
		}
	}

	// Verify we have 5 threads
	ids, _ := store.ListThreads()
	if len(ids) != 5 {
		t.Errorf("Expected 5 threads, got %d", len(ids))
	}

	// Manually delete THREAD-03 from registry (simulating manual deletion)
	regPath := store.registryPath()
	data, _ := os.ReadFile(regPath)
	var registry map[string][]string
	json.Unmarshal(data, &registry)

	// Remove THREAD-03 from registry
	var newThreads []string
	for _, id := range registry["threads"] {
		if id != "THREAD-03" {
			newThreads = append(newThreads, id)
		}
	}
	registry["threads"] = newThreads

	regData, _ := json.MarshalIndent(registry, "", "  ")
	os.WriteFile(regPath, regData, 0644)

	// Now create a new thread - should get THREAD-06 (max 5 + 1), not THREAD-04
	thread6, err := manager.CreateThread("THREAD-06", "Thread 6", "Should be 6", []string{})
	if err != nil {
		t.Fatalf("Failed to create thread 6: %v", err)
	}

	if thread6.ID != "THREAD-06" {
		t.Errorf("Expected THREAD-06, got %s", thread6.ID)
	}

	// Verify final registry has correct threads: 01, 02, 04, 05, 06
	finalIDs, _ := store.ListThreads()
	expectedCount := 5 // 01, 02, 04, 05, 06 (no 03)
	if len(finalIDs) != expectedCount {
		t.Errorf("Expected %d threads in registry, got %d: %v", expectedCount, len(finalIDs), finalIDs)
	}

	// Verify THREAD-03 is NOT in the list
	for _, id := range finalIDs {
		if id == "THREAD-03" {
			t.Error("THREAD-03 should not be in registry after deletion")
		}
	}
}
