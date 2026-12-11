package aivensync

import (
	"testing"
	"time"
)

func TestShouldEmit(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name          string
		lastAckedTime time.Time
		ackedIDs      map[string]struct{}
		event         *AivenEvent
		want          bool
	}{
		{
			name:  "cold start emits everything",
			event: &AivenEvent{ID: "a", CreateTime: now},
			want:  true,
		},
		{
			name:          "event older than marker is skipped",
			lastAckedTime: now,
			ackedIDs:      map[string]struct{}{"a": {}},
			event:         &AivenEvent{ID: "b", CreateTime: now.Add(-time.Second)},
			want:          false,
		},
		{
			name:          "already acked event at marker time is skipped",
			lastAckedTime: now,
			ackedIDs:      map[string]struct{}{"a": {}},
			event:         &AivenEvent{ID: "a", CreateTime: now},
			want:          false,
		},
		{
			name:          "unseen event at marker time is emitted",
			lastAckedTime: now,
			ackedIDs:      map[string]struct{}{"a": {}},
			event:         &AivenEvent{ID: "b", CreateTime: now},
			want:          true,
		},
		{
			name:          "event newer than marker is emitted",
			lastAckedTime: now,
			ackedIDs:      map[string]struct{}{"a": {}},
			event:         &AivenEvent{ID: "b", CreateTime: now.Add(time.Second)},
			want:          true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := AivenSync{lastAckedTime: tt.lastAckedTime, ackedIDs: tt.ackedIDs}
			if got := as.shouldEmit(tt.event); got != tt.want {
				t.Errorf("shouldEmit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAck(t *testing.T) {
	now := time.Now()

	t.Run("newer event resets acked IDs", func(t *testing.T) {
		as := AivenSync{
			lastAckedTime: now,
			ackedIDs:      map[string]struct{}{"a": {}, "b": {}},
		}

		as.ack(&AivenEvent{ID: "c", CreateTime: now.Add(time.Second)})

		if !as.lastAckedTime.Equal(now.Add(time.Second)) {
			t.Errorf("lastAckedTime = %v, want %v", as.lastAckedTime, now.Add(time.Second))
		}
		if len(as.ackedIDs) != 1 {
			t.Fatalf("ackedIDs = %v, want only c", as.ackedIDs)
		}
		if _, ok := as.ackedIDs["c"]; !ok {
			t.Errorf("ackedIDs = %v, want c", as.ackedIDs)
		}
	})

	t.Run("event at marker time accumulates acked IDs", func(t *testing.T) {
		as := AivenSync{
			lastAckedTime: now,
			ackedIDs:      map[string]struct{}{"a": {}},
		}

		as.ack(&AivenEvent{ID: "b", CreateTime: now})

		if !as.lastAckedTime.Equal(now) {
			t.Errorf("lastAckedTime = %v, want %v", as.lastAckedTime, now)
		}
		if len(as.ackedIDs) != 2 {
			t.Fatalf("ackedIDs = %v, want a and b", as.ackedIDs)
		}
	})
}
