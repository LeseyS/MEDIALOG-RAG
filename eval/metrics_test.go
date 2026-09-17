package main

import "testing"

func TestRankOfFindsFirstExpectedSection(t *testing.T) {
	tests := []struct {
		name     string
		keys     []string
		expected []string
		want     int
	}{
		{
			name:     "first place",
			keys:     []string{"passwords", "actionlog"},
			expected: []string{"passwords"},
			want:     1,
		},
		{
			name:     "third place",
			keys:     []string{"actionlog", "access", "passwords"},
			expected: []string{"passwords"},
			want:     3,
		},
		{
			name:     "earliest of several expected sections wins",
			keys:     []string{"actionlog", "access", "passwords"},
			expected: []string{"passwords", "access"},
			want:     2,
		},
		{
			name:     "not found",
			keys:     []string{"actionlog", "access"},
			expected: []string{"passwords"},
			want:     0,
		},
		{
			name:     "empty result",
			keys:     nil,
			expected: []string{"passwords"},
			want:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rankOf(tt.keys, tt.expected); got != tt.want {
				t.Errorf("rank = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMetricCountsRecallAndReciprocalRank(t *testing.T) {
	var m metric

	for i, rank := range []int{1, 2, 4, 0, 5} {
		m.add(string(rune('a'+i)), rank)
	}

	if m.questions != 5 {
		t.Fatalf("questions = %d, want 5", m.questions)
	}

	checks := []struct {
		name string
		got  float64
		want float64
	}{
		{name: "recall@1", got: m.share(m.recallAt1), want: 1.0 / 5},
		{name: "recall@3", got: m.share(m.recallAt3), want: 2.0 / 5},
		{name: "recall@5", got: m.share(m.recallAt5), want: 4.0 / 5},
		{name: "mrr", got: m.mrr(), want: (1 + 1.0/2 + 1.0/4 + 1.0/5) / 5},
	}

	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}

	if len(m.misses) != 1 || m.misses[0] != "d" {
		t.Errorf("misses = %v, want the fourth question only", m.misses)
	}
}

func TestEmptyMetricDoesNotDivideByZero(t *testing.T) {
	var m metric

	if m.share(m.recallAt1) != 0 || m.mrr() != 0 {
		t.Errorf("empty metric = %v / %v, want zeros", m.share(m.recallAt1), m.mrr())
	}
}

func TestQuestionSetValidation(t *testing.T) {
	valid := question{ID: "q01", Query: "пароль пользователя", Expect: []string{"passwords"}, Style: styleVerbatim}

	tests := []struct {
		name      string
		questions []question
		wantError bool
	}{
		{name: "valid set", questions: []question{valid}},
		{name: "empty set", questions: nil, wantError: true},
		{name: "duplicate id", questions: []question{valid, valid}, wantError: true},
		{
			name:      "blank query",
			questions: []question{{ID: "q01", Query: "   ", Expect: []string{"passwords"}, Style: styleVerbatim}},
			wantError: true,
		},
		{
			name:      "no expected sections",
			questions: []question{{ID: "q01", Query: "пароль", Style: styleVerbatim}},
			wantError: true,
		},
		{
			name:      "unknown style",
			questions: []question{{ID: "q01", Query: "пароль", Expect: []string{"passwords"}, Style: "guess"}},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := questionSet{Questions: tt.questions}.validate()
			if (err != nil) != tt.wantError {
				t.Errorf("error = %v, want error %t", err, tt.wantError)
			}
		})
	}
}
