// Package threads provides public access to Compass thread management.
// This is the public API for thread operations.
package threads

import (
	"github.com/kamiquasi/tools/compass/internal/threads"
)

// Manager exposes Compass thread manager publicly.
type Manager = threads.Manager

// Store exposes Compass thread store publicly.
type Store = threads.Store

// Thread exposes Compass thread model publicly.
type Thread = threads.Thread

// Category exposes Compass category type publicly.
type Category = threads.Category

// Subcategory exposes Compass subcategory type publicly.
type Subcategory = threads.Subcategory

// IntentDescriptor exposes Compass intent descriptor type publicly.
type IntentDescriptor = threads.IntentDescriptor

// ThreadStatus exposes Compass thread status type publicly.
type ThreadStatus = threads.ThreadStatus

// Thread status constants
const (
	ThreadActive            ThreadStatus = threads.ThreadActive
	ThreadPausedWaiting     ThreadStatus = threads.ThreadPausedWaiting
	ThreadPausedDeprioritized ThreadStatus = threads.ThreadPausedDeprioritized
	ThreadParkedLongTerm    ThreadStatus = threads.ThreadParkedLongTerm
	ThreadBlocked           ThreadStatus = threads.ThreadBlocked
	ThreadClosed            ThreadStatus = threads.ThreadClosed
)

// LinkedObject exposes linked object model publicly.
type LinkedObject = threads.LinkedObject

// Plan exposes plan model publicly.
type Plan = threads.Plan

// PlanStatus exposes plan status type publicly.
type PlanStatus = threads.PlanStatus

// Plan status constants
const (
	PlanDraft    PlanStatus = threads.PlanDraft
	PlanActive   PlanStatus = threads.PlanActive
	PlanObsolete PlanStatus = threads.PlanObsolete
)

// PlanStep exposes plan step model publicly.
type PlanStep = threads.PlanStep

// PlanStepStatus exposes plan step status type publicly.
type PlanStepStatus = threads.PlanStepStatus

// Plan step status constants
const (
	PlanStepPending PlanStepStatus = threads.PlanStepPending
	PlanStepDone    PlanStepStatus = threads.PlanStepDone
	PlanStepSkipped PlanStepStatus = threads.PlanStepSkipped
)

// ThreadNote exposes thread note model publicly.
type ThreadNote = threads.ThreadNote

// ThreadNoteType exposes thread note type publicly.
type ThreadNoteType = threads.ThreadNoteType

// Thread category constants
const (
	CategoryObjective   Category = threads.CategoryObjective
	CategoryExploration Category = threads.CategoryExploration
	CategoryTension     Category = threads.CategoryTension
	CategoryBackground  Category = threads.CategoryBackground
	CategoryIdentity    Category = threads.CategoryIdentity
	CategoryDeferred    Category = threads.CategoryDeferred
)

// NewStore creates a new thread store.
func NewStore(baseDir string) *Store {
	return threads.NewStore(baseDir)
}

// NewManager creates a new thread manager.
func NewManager(store *Store, bus any) *Manager {
	// Note: bus is any to avoid importing sentinel
	return threads.NewManager(store, nil)
}
