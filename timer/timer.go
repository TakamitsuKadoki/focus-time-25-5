package timer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Mode string

const (
	ModePomodoro Mode = "pomodoro" // 25分/5分
	Mode5217     Mode = "52-17"    // 52分/17分
)

type Phase string

const (
	PhaseFocus Phase = "focus"
	PhaseBreak Phase = "break"
)

type State string

const (
	StateStopped State = "stopped"
	StateRunning State = "running"
	StatePaused  State = "paused"
)

type Timer struct {
	mu              sync.RWMutex
	mode            Mode
	phase           Phase
	state           State
	remaining       time.Duration
	focusDuration   time.Duration
	breakDuration   time.Duration
	completedCount  int
	lastTick        time.Time
	onPhaseComplete func(phase Phase)
	history         *History
}

type History struct {
	mu      sync.RWMutex
	Records map[string]int `json:"records"` // "2024-01-15" -> count
	path    string
}

type DailyRecord struct {
	Date  string
	Count int
}

func newHistory() *History {
	homeDir, _ := os.UserHomeDir()
	historyPath := filepath.Join(homeDir, ".focus-timer-history.json")

	h := &History{
		Records: make(map[string]int),
		path:    historyPath,
	}
	h.load()
	return h
}

func (h *History) load() {
	data, err := os.ReadFile(h.path)
	if err != nil {
		return
	}
	json.Unmarshal(data, &h.Records)
}

func (h *History) save() {
	data, err := json.MarshalIndent(h.Records, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(h.path, data, 0644)
}

func (h *History) Increment() {
	h.mu.Lock()
	defer h.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	h.Records[today]++
	h.save()
}

func (h *History) GetTodayCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	today := time.Now().Format("2006-01-02")
	return h.Records[today]
}

func (h *History) GetWeekRecords() []DailyRecord {
	h.mu.RLock()
	defer h.mu.RUnlock()

	records := make([]DailyRecord, 7)
	now := time.Now()

	for i := 6; i >= 0; i-- {
		date := now.AddDate(0, 0, -i)
		dateStr := date.Format("2006-01-02")
		records[6-i] = DailyRecord{
			Date:  date.Format("1/2"),
			Count: h.Records[dateStr],
		}
	}
	return records
}

func New() *Timer {
	history := newHistory()
	return &Timer{
		mode:           ModePomodoro,
		phase:          PhaseFocus,
		state:          StateStopped,
		focusDuration:  25 * time.Minute,
		breakDuration:  5 * time.Minute,
		remaining:      25 * time.Minute,
		completedCount: history.GetTodayCount(),
		history:        history,
	}
}

func (t *Timer) SetMode(mode Mode) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.mode = mode
	switch mode {
	case ModePomodoro:
		t.focusDuration = 25 * time.Minute
		t.breakDuration = 5 * time.Minute
	case Mode5217:
		t.focusDuration = 52 * time.Minute
		t.breakDuration = 17 * time.Minute
	}
	t.phase = PhaseFocus
	t.state = StateStopped
	t.remaining = t.focusDuration
}

func (t *Timer) SetOnPhaseComplete(callback func(phase Phase)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.onPhaseComplete = callback
}

func (t *Timer) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state == StateRunning {
		return
	}
	t.state = StateRunning
	t.lastTick = time.Now()
}

func (t *Timer) Pause() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state != StateRunning {
		return
	}
	t.state = StatePaused
}

func (t *Timer) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.state = StateStopped
	t.phase = PhaseFocus
	t.remaining = t.focusDuration
}

func (t *Timer) Tick() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state != StateRunning {
		return false
	}

	now := time.Now()
	elapsed := now.Sub(t.lastTick)
	t.lastTick = now

	t.remaining -= elapsed
	if t.remaining <= 0 {
		completedPhase := t.phase
		if t.phase == PhaseFocus {
			// フォーカス完了 → 休憩に自動移行
			t.completedCount++
			t.history.Increment()
			t.phase = PhaseBreak
			t.remaining = t.breakDuration
		} else {
			// 休憩完了 → 次のフォーカスの準備（停止状態）
			t.phase = PhaseFocus
			t.remaining = t.focusDuration
			t.state = StateStopped
		}

		if t.onPhaseComplete != nil {
			go t.onPhaseComplete(completedPhase)
		}
		return true
	}
	return false
}

func (t *Timer) GetStatus() TimerStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return TimerStatus{
		Mode:           t.mode,
		Phase:          t.phase,
		State:          t.state,
		Remaining:      t.remaining,
		CompletedCount: t.completedCount,
		WeekRecords:    t.history.GetWeekRecords(),
	}
}

type TimerStatus struct {
	Mode           Mode
	Phase          Phase
	State          State
	Remaining      time.Duration
	CompletedCount int
	WeekRecords    []DailyRecord
}

func (s TimerStatus) RemainingMinutes() int {
	return int(s.Remaining.Minutes())
}

func (s TimerStatus) RemainingSeconds() int {
	return int(s.Remaining.Seconds()) % 60
}

func (s TimerStatus) FormattedTime() string {
	minutes := s.RemainingMinutes()
	seconds := s.RemainingSeconds()
	return formatTime(minutes, seconds)
}

func formatTime(minutes, seconds int) string {
	return pad(minutes) + ":" + pad(seconds)
}

func pad(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}

func (s TimerStatus) PhaseLabel() string {
	if s.Phase == PhaseFocus {
		return "フォーカス"
	}
	return "休憩"
}

func (s TimerStatus) ModeLabel() string {
	if s.Mode == ModePomodoro {
		return "ポモドーロ (25/5)"
	}
	return "52/17"
}

func (s TimerStatus) IsRunning() bool {
	return s.State == StateRunning
}

func (s TimerStatus) IsPaused() bool {
	return s.State == StatePaused
}

func (s TimerStatus) IsStopped() bool {
	return s.State == StateStopped
}
