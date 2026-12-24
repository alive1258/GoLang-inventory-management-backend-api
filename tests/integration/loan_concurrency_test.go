package integration

import (
	"context"
	"sync"
	"testing"

	"library-management-api/internal/config"
	"library-management-api/internal/database"
	"library-management-api/internal/modules/loans"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestConcurrentIssue ensures two simultaneous issue attempts on the same
// copy only allow one to succeed.
func TestConcurrentIssue(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	ctx := context.Background()
	db, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	require.NoError(t, err)
	defer db.Close()

	// Seed a copy and two members
	copyID := uuid.NewString()
	member1 := uuid.NewString()
	member2 := uuid.NewString()

	// ... set up fixtures (books, copies, members) ...

	repo := loans.NewRepository(db.Pool)
	svc := loans.NewService(repo, db.Pool, cfg)

	var wg sync.WaitGroup
	results := make([]error, 2)

	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := svc.Issue(ctx, loans.IssueRequest{
			MemberID:   member1,
			BookCopyID: copyID,
		}, "librarian-id")
		results[0] = err
	}()
	go func() {
		defer wg.Done()
		_, err := svc.Issue(ctx, loans.IssueRequest{
			MemberID:   member2,
			BookCopyID: copyID,
		}, "librarian-id")
		results[1] = err
	}()
	wg.Wait()

	successCount := 0
	for _, err := range results {
		if err == nil {
			successCount++
		}
	}
	require.Equal(t, 1, successCount, "exactly one concurrent issue should succeed")
}