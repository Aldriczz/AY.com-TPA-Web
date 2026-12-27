package repository

import (
	"context"
	"testing"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	"gitHub.com/Aldriczz/AY.com-backend/common/testdb"
	"gitHub.com/Aldriczz/AY.com-backend/services/thread-service/internal/database"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// seedThread stores a thread by alice that has one media file and one reply by bob.
func seedThread(t *testing.T, db *gorm.DB) string {
	t.Helper()
	threadID := uuid.NewString()
	for _, row := range []any{
		&models.Thread{ThreadID: threadID, UserID: "alice"},
		&models.Thread{ThreadID: uuid.NewString(), UserID: "bob", ParentThreadID: &threadID},
		&models.ThreadMedia{MediaID: uuid.NewString(), ThreadID: threadID},
	} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	return threadID
}

func count(t *testing.T, db *gorm.DB, model any) int64 {
	t.Helper()
	var n int64
	if err := db.Model(model).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestThreadOwnership(t *testing.T) {
	db := testdb.Open(t)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := NewThreadRepository(db)
	ctx := context.Background()
	threadID := seedThread(t, db)

	isPinned := func() bool {
		var thread models.Thread
		if err := db.First(&thread, "thread_id = ?", threadID).Error; err != nil {
			t.Fatal(err)
		}
		return thread.IsPinned
	}

	for _, lastPin := range []string{"", uuid.NewString()} {
		resp := repo.PinThread(ctx, &pb_thread.PinThreadRequest{ThreadId: threadID, UserId: "bob", LastPin: lastPin})
		if resp.Success || isPinned() {
			t.Errorf("bob pinned alice's thread (last pin %q)", lastPin)
		}
	}
	if resp := repo.PinThread(ctx, &pb_thread.PinThreadRequest{ThreadId: threadID, UserId: "alice"}); !resp.Success || !isPinned() {
		t.Errorf("alice could not pin her own thread: %s", resp.Message)
	}

	resp := repo.DeleteThread(ctx, &pb_thread.DeleteThreadRequest{ThreadId: threadID, UserId: "bob"})
	if resp.Success || resp.Message != ThreadNotFoundMessage {
		t.Errorf("bob deleting alice's thread: %+v", resp)
	}
	if threads, media := count(t, db, &models.Thread{}), count(t, db, &models.ThreadMedia{}); threads != 2 || media != 1 {
		t.Errorf("refused delete still removed data: %d threads, %d media left", threads, media)
	}

	if resp := repo.DeleteThread(ctx, &pb_thread.DeleteThreadRequest{ThreadId: threadID, UserId: "alice"}); !resp.Success {
		t.Errorf("alice could not delete her own thread: %s", resp.Message)
	}
	if threads, media := count(t, db, &models.Thread{}), count(t, db, &models.ThreadMedia{}); threads != 0 || media != 0 {
		t.Errorf("delete left %d threads and %d media", threads, media)
	}
}
