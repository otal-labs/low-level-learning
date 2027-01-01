package chat

import (
	"errors"
	"sync"
	"testing"

	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

func TestMessagesAddedAtOnceAreAllKept(t *testing.T) {
	s := New(storetest.New(t))
	thread, err := s.Create("", "")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := s.Add(thread.ID, Message{Role: Learner, Text: "What is a pointer?"}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	got, err := s.Get(thread.ID)
	if err != nil || len(got.Messages) != 20 || got.Title != "What is a pointer?" {
		t.Errorf("kept %d messages under %q, %v", len(got.Messages), got.Title, err)
	}
}

func TestADeletedConversationStaysDeleted(t *testing.T) {
	s := New(storetest.New(t))
	thread, _ := s.Create("", "")
	if err := s.Delete(thread.ID); err != nil {
		t.Fatal(err)
	}
	// An answer may still have been on its way.
	if _, err := s.Add(thread.ID, Message{Role: Tutor, Text: "late"}); !errors.Is(err, ErrGone) {
		t.Errorf("added to a deleted conversation: %v", err)
	}
	if list, _ := s.List(""); len(list) != 0 {
		t.Errorf("it came back: %+v", list)
	}
}
