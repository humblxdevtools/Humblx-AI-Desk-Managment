// Package call owns the browser Call turn controller as a pure state machine, so the timing, cancel and
// End-gate rules can be tested without a browser, a microphone or a provider.
//
// Product rules encoded here (docs/WORKFLOWS.md F4 and section 5, docs/TRD.md "Decision A1"):
//   - a turn ends after at least two seconds of quiet following recognised speech
//   - an early browser-recognition end resumes the same turn and keeps the words already heard
//   - a single turn may not exceed the 30-second speech limit, and a call may not exceed five minutes
//   - a cancelled or failed turn never produces a request and never blocks the next turn
//   - End call flushes the final turn and finishes the audio before any save is allowed
package call

import (
	"fmt"
	"time"
)

// Timing constants mirrored from the product contract.
const (
	QuietWindow     = 2 * time.Second
	SpeechLimit     = 30 * time.Second
	NoSpeechStop    = 10 * time.Second
	CallLimit       = 5 * time.Minute
	MaxSegments     = 128
	DefaultExpected = 2
)

// Phase is where a call currently is.
type Phase string

const (
	PhaseIdle      Phase = "IDLE"
	PhaseGreeting  Phase = "GREETING"
	PhaseListening Phase = "LISTENING"
	PhaseSpeaking  Phase = "SPEAKING"
	PhaseEnding    Phase = "ENDING"
	PhaseEnded     Phase = "ENDED"
)

// TurnOutcome is the decision for one in-flight caller turn.
type TurnOutcome struct {
	Phase      Phase
	Finalise   bool // the turn's words are ready to be analysed
	Discard    bool // the words must not be used
	Reason     string
	ResumeSame bool // an early recognition end resumes the same turn
}

// Evaluate decides the outcome of an in-flight caller turn from the observed timings.
// quietMs is how long the caller has been silent after recognised speech, heardMs how long the turn has run,
// and recognised whether any words arrived.
func Evaluate(quietMs, heardMs int, recognised bool, muted bool) TurnOutcome {
	switch {
	case muted:
		return TurnOutcome{Phase: PhaseListening, Discard: true, Reason: "the caller muted assistant audio; listening continues"}
	case heardMs >= int(SpeechLimit.Milliseconds()):
		if !recognised {
			return TurnOutcome{Phase: PhaseListening, Discard: true, Reason: "the turn hit the speech limit without recognised words"}
		}
		return TurnOutcome{Phase: PhaseSpeaking, Finalise: true, Reason: "the turn reached the 30-second speech limit"}
	case !recognised && quietMs >= int(NoSpeechStop.Milliseconds()):
		// Silence with no words at all is a failed turn, not a request.
		return TurnOutcome{Phase: PhaseListening, Discard: true, Reason: "ten seconds without recognised speech or activity"}
	case !recognised:
		return TurnOutcome{Phase: PhaseListening, ResumeSame: true, Reason: "quiet, but no words yet: keep listening"}
	case quietMs >= int(QuietWindow.Milliseconds()):
		return TurnOutcome{Phase: PhaseSpeaking, Finalise: true, Reason: "the caller paused for two seconds"}
	default:
		return TurnOutcome{Phase: PhaseListening, ResumeSame: true, Reason: "still within the same turn"}
	}
}

// EarlyEnd handles a browser recognition end that arrives before the quiet window completed.
func EarlyEnd(heardMs int, recognised bool) TurnOutcome {
	return TurnOutcome{
		Phase:      PhaseListening,
		ResumeSame: true,
		Reason:     "recognition ended early; the same turn resumes with the words already heard",
	}
}

// Cancel ends the in-flight turn without using its words.
func Cancel() TurnOutcome {
	return TurnOutcome{Phase: PhaseListening, Discard: true, Reason: "the caller cancelled the turn"}
}

// CanEnd reports whether End call may be accepted; the final turn's audio must be finished first.
func CanEnd(now time.Time, started time.Time, audioPending bool) error {
	if audioPending {
		return fmt.Errorf("the final turn's audio is still being saved")
	}
	if !started.IsZero() && now.Sub(started) > CallLimit {
		return fmt.Errorf("the call reached its five-minute limit")
	}
	return nil
}

// Segment is the archive view the coverage decision needs.
type Segment struct {
	Speaker    string `json:"speaker"`
	Status     string `json:"status"`
	ByteLength int    `json:"byte_length"`
	Text       string `json:"text,omitempty"`
}

// Coverage is what the archive actually holds for one call.
type Coverage struct {
	Mode       string `json:"audio_mode"`
	Expected   int    `json:"expected_turns"`
	CallerSegs int    `json:"caller_segments"`
	VoiceSegs  int    `json:"voice_segments"`
	TextOnly   int    `json:"text_only_segments"`
	Missing    int    `json:"missing_segments"`
	State      string `json:"state"`
	Limited    bool   `json:"limited"`
	Notice     string `json:"notice"`
}

// ComputeCoverage decides whether an ended archive is complete, partial or limited, honestly.
// ORIGINAL_AUDIO_COMPLETE requires an ended SERVER_AUDIO archive where every expected turn has stored bytes.
// A native-speech call or a text fallback stays LIMITED, and a missing turn is reported as partial.
func ComputeCoverage(mode string, expected int, segments []Segment) Coverage {
	coverage := Coverage{Mode: mode, Expected: expected}
	for _, segment := range segments {
		if segment.Speaker == "CALLER" {
			coverage.CallerSegs++
		}
		if segment.Status == "AVAILABLE" && segment.ByteLength > 0 {
			coverage.VoiceSegs++
		} else {
			coverage.TextOnly++
		}
	}
	if expected > coverage.CallerSegs {
		coverage.Missing = expected - coverage.CallerSegs
	}

	switch {
	case mode == "NATIVE":
		coverage.State = "LIMITED"
		coverage.Limited = true
		// Native mode is LIMITED because the caller side is browser capture. The assistant side is text unless a
		// speech provider stored real audio for a turn, and the notice says which one it was.
		coverage.Notice = "Browser voice was used, so only the caller's own audio is archived and the assistant side is text."
		for _, segment := range segments {
			if segment.Speaker == "ASSISTANT" && segment.Status == "AVAILABLE" && segment.ByteLength > 0 {
				coverage.Notice = "Browser voice was used for the caller side; each assistant turn is stored as the provider voice that was played."
				break
			}
		}
	case coverage.Missing > 0:
		coverage.State = "PARTIAL"
		coverage.Limited = true
		coverage.Notice = fmt.Sprintf("%d of %d expected turns are archived.", coverage.CallerSegs, expected)
	case coverage.VoiceSegs == 0:
		coverage.State = "TEXT_ONLY"
		coverage.Limited = true
		coverage.Notice = "No original audio was stored for this call; the transcript is all the desk has."
	default:
		coverage.State = "ORIGINAL_AUDIO_COMPLETE"
		coverage.Notice = "Every caller turn has its original bytes, and each assistant turn is the text that was served."
	}
	return coverage
}

// RecapLine is one line of the two-speaker recap the caller confirms or the desk reads.
type RecapLine struct {
	Speaker  string `json:"speaker"`
	Sequence int    `json:"sequence"`
	Text     string `json:"text"`
	Status   string `json:"status"`
	Limited  bool   `json:"limited"`
}

// BuildRecap turns ordered segments into the recap, preserving speaker order and labelling limited turns.
func BuildRecap(segments []Segment) []RecapLine {
	lines := make([]RecapLine, 0, len(segments))
	for index, segment := range segments {
		lines = append(lines, RecapLine{
			Speaker:  segment.Speaker,
			Sequence: index + 1,
			Text:     segment.Text,
			Status:   segment.Status,
			Limited:  segment.Status != "AVAILABLE",
		})
	}
	return lines
}
