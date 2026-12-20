package call

import (
	"testing"
	"time"
)

func TestQuietWindowFinalisesOnlyAfterSpeech(t *testing.T) {
	// Two seconds of quiet after recognised words finalises the turn.
	outcome := Evaluate(2000, 4000, true, false)
	if !outcome.Finalise || outcome.Phase != PhaseSpeaking {
		t.Fatalf("want a finalised turn, got %+v", outcome)
	}

	// Two seconds of quiet with no words keeps the same turn alive instead of saving an empty request.
	silent := Evaluate(2500, 3000, false, false)
	if silent.Finalise || !silent.ResumeSame {
		t.Fatalf("silence alone must not finalise a turn: %+v", silent)
	}

	// Ten seconds without recognised speech or activity discards the turn.
	dead := Evaluate(10000, 10000, false, false)
	if !dead.Discard || dead.Finalise {
		t.Fatalf("a silent turn must be discarded: %+v", dead)
	}
}

func TestSpeechLimitFinalisesWithWordsAndDiscardsWithout(t *testing.T) {
	long := Evaluate(0, 30500, true, false)
	if !long.Finalise {
		t.Fatalf("the 30-second limit must finalise a turn that has words: %+v", long)
	}
	empty := Evaluate(100, 30500, false, false)
	if empty.Finalise || !empty.Discard {
		t.Fatalf("an over-long turn without words must be discarded: %+v", empty)
	}
}

func TestEarlyRecognitionEndResumesTheSameTurn(t *testing.T) {
	outcome := EarlyEnd(900, true)
	if !outcome.ResumeSame || outcome.Discard || outcome.Finalise {
		t.Fatalf("an early end must resume the same turn and keep the words: %+v", outcome)
	}
}

func TestCancelDiscardsWords(t *testing.T) {
	outcome := Cancel()
	if !outcome.Discard || outcome.Finalise {
		t.Fatalf("a cancelled turn must not be used: %+v", outcome)
	}
}

func TestMuteKeepsListeningWithoutUsingTheTurn(t *testing.T) {
	outcome := Evaluate(3000, 4000, true, true)
	if outcome.Finalise || !outcome.Discard {
		t.Fatalf("a muted turn must not be saved: %+v", outcome)
	}
}

func TestEndGateWaitsForAudio(t *testing.T) {
	now := time.Now()
	if err := CanEnd(now, now.Add(-30*time.Second), true); err == nil {
		t.Fatal("End must wait for the final turn's audio")
	}
	if err := CanEnd(now, now.Add(-30*time.Second), false); err != nil {
		t.Fatalf("a finished turn may end the call: %v", err)
	}
	if err := CanEnd(now, now.Add(-6*time.Minute), false); err == nil {
		t.Fatal("the five-minute limit must refuse a longer call")
	}
}

func TestCoverageHonestStates(t *testing.T) {
	// expected counts the caller turns the controller believed it produced.
	full := ComputeCoverage("SERVER_AUDIO", 1, []Segment{
		{Speaker: "CALLER", Status: "AVAILABLE", ByteLength: 4096},
		{Speaker: "ASSISTANT", Status: "AVAILABLE", ByteLength: 2048},
	})
	if full.State != "ORIGINAL_AUDIO_COMPLETE" || full.Limited {
		t.Fatalf("a complete two-sided archive must not be limited: %+v", full)
	}

	partial := ComputeCoverage("SERVER_AUDIO", 2, []Segment{
		{Speaker: "CALLER", Status: "AVAILABLE", ByteLength: 4096},
	})
	if partial.State != "PARTIAL" || partial.Missing != 1 || !partial.Limited {
		t.Fatalf("a missing turn must read as PARTIAL: %+v", partial)
	}

	native := ComputeCoverage("NATIVE", 1, []Segment{{Speaker: "CALLER", Status: "TEXT_ONLY"}})
	if native.State != "LIMITED" || !native.Limited {
		t.Fatalf("native voice is LIMITED by design: %+v", native)
	}
	if native.Notice != "Browser voice was used, so only the caller's own audio is archived and the assistant side is text." {
		t.Fatalf("a native call without assistant audio must say the assistant side is text: %q", native.Notice)
	}

	nativeVoiced := ComputeCoverage("NATIVE", 1, []Segment{
		{Speaker: "CALLER", Status: "AVAILABLE", ByteLength: 4096},
		{Speaker: "ASSISTANT", Status: "AVAILABLE", ByteLength: 119996},
	})
	if nativeVoiced.State != "LIMITED" || !nativeVoiced.Limited {
		t.Fatalf("native voice stays LIMITED even when the assistant side has provider audio: %+v", nativeVoiced)
	}
	if nativeVoiced.Notice != "Browser voice was used for the caller side; each assistant turn is stored as the provider voice that was played." {
		t.Fatalf("a voiced assistant turn must not be described as text: %q", nativeVoiced.Notice)
	}

	textOnly := ComputeCoverage("SERVER_AUDIO", 0, []Segment{{Speaker: "ASSISTANT", Status: "TEXT_ONLY"}})
	if textOnly.State != "TEXT_ONLY" || !textOnly.Limited {
		t.Fatalf("a text-only archive must say so: %+v", textOnly)
	}
}

func TestRecapKeepsSpeakerOrderAndLabelsLimitedTurns(t *testing.T) {
	lines := BuildRecap([]Segment{
		{Speaker: "ASSISTANT", Status: "AVAILABLE", Text: "How can I help?"},
		{Speaker: "CALLER", Status: "TEXT_ONLY", Text: "two towels"},
	})
	if len(lines) != 2 || lines[0].Speaker != "ASSISTANT" || lines[0].Sequence != 1 || lines[1].Sequence != 2 {
		t.Fatalf("recap order is wrong: %+v", lines)
	}
	if lines[0].Limited || !lines[1].Limited {
		t.Fatalf("only the text-only turn is limited: %+v", lines)
	}
}
