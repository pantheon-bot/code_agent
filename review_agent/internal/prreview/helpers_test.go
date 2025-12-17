package prreview

import (
	"strings"
	"testing"
)

func TestBuildIssueFinderPromptContainsInstructions(t *testing.T) {
	task := "https://github.com/org/repo/pull/42"
	got := buildIssueFinderPrompt(task, "/workspace/change_analysis.md")

	required := []string{
		"Task: " + task,
		universalStudyLine,
		"Change Analysis at:",
		"Review the code changes against the base branch",
		"git merge-base HEAD BASE_BRANCH",
		"git diff MERGE_BASE_SHA",
		"Provide prioritized, actionable findings",
	}

	for _, req := range required {
		if !strings.Contains(got, req) {
			t.Errorf("prompt missing required text: %q", req)
		}
	}
}

func TestBuildHasRealIssuePromptContainsContractAndSentinel(t *testing.T) {
	prompt := buildHasRealIssuePrompt("No P0/P1 issues found")
	required := []string{
		"strict triage",
		"Contract:",
		"No P0/P1 issues found",
		"Reply ONLY with JSON",
		"has_issue",
		"Review report:",
	}
	for _, needle := range required {
		if !strings.Contains(prompt, needle) {
			t.Fatalf("hasRealIssue prompt missing %q: %q", needle, prompt)
		}
	}
}

func TestBuildReviewerPromptContainsRoleDirectives(t *testing.T) {
	prompt := buildLogicAnalystPrompt("some task", "some issue", "/workspace/change_analysis.md")
	requiredPhrases := []string{
		"REVIEWER",
		universalStudyLine,
		"Simulate a group of senior programmers",
		"Chesterton's Fence",
		"VERDICT",
		"Change Analysis at:",
	}
	for _, phrase := range requiredPhrases {
		if !strings.Contains(prompt, phrase) {
			t.Errorf("reviewer prompt missing directive: %q", phrase)
		}
	}
}

func TestBuildTesterPromptContainsRoleDirectives(t *testing.T) {
	prompt := buildTesterPrompt("some task", "some issue", "/workspace/change_analysis.md")
	requiredPhrases := []string{
		"TESTER",
		universalStudyLine,
		"Simulate a QA engineer",
		"MUST actually run code",
		"Do NOT fabricate",
		"VERDICT",
		"include the key command or code snippet",
		"Change Analysis at:",
	}
	for _, phrase := range requiredPhrases {
		if !strings.Contains(prompt, phrase) {
			t.Errorf("tester prompt missing directive: %q", phrase)
		}
	}
}

func TestBuildExchangePromptIncludesSelfPeerAndReviewerGuidance(t *testing.T) {
	prompt := buildExchangePrompt("reviewer", "task", "issue", "/workspace/change_analysis.md", "my old verdict", "peer said hello")
	required := []string{
		"my old verdict",
		"peer said hello",
		"YOUR PREVIOUS OPINION",
		"PEER'S OPINION",
		"logic analysis",
		"Do NOT claim you ran tests",
	}
	for _, needle := range required {
		if !strings.Contains(prompt, needle) {
			t.Fatalf("reviewer exchange prompt missing %q: %q", needle, prompt)
		}
	}
}

func TestBuildExchangePromptProvidesTesterGuidance(t *testing.T) {
	prompt := buildExchangePrompt("tester", "task", "issue", "/workspace/change_analysis.md", "my reproduction log", "peer logic view")
	required := []string{
		"my reproduction log",
		"peer logic view",
		"YOUR PREVIOUS OPINION",
		"PEER'S OPINION",
		"run code",
		"real execution evidence",
	}
	for _, needle := range required {
		if !strings.Contains(prompt, needle) {
			t.Fatalf("tester exchange prompt missing %q: %q", needle, prompt)
		}
	}
}

func TestBuildAlignmentPromptContainsInputs(t *testing.T) {
	alpha := Transcript{Text: "A says # VERDICT: CONFIRMED"}
	beta := Transcript{Text: "B says # VERDICT: CONFIRMED"}
	issue := "ISSUE: sample"
	prompt := buildAlignmentPrompt(issue, alpha, beta)
	required := []string{
		issue,
		alpha.Text,
		beta.Text,
		"Reply ONLY JSON",
		"agree=true",
	}
	for _, needle := range required {
		if !strings.Contains(prompt, needle) {
			t.Fatalf("alignment prompt missing %q: %q", needle, prompt)
		}
	}
}

func TestBuildScoutPromptWritesToPath(t *testing.T) {
	prompt := buildScoutPrompt("task", "/workspace/change_analysis.md")
	required := []string{
		"Role: SCOUT",
		universalStudyLine,
		"Write the analysis to:",
		"/workspace/change_analysis.md",
		"# CHANGE ANALYSIS",
		"High-Risk Areas (ranked)",
		"Before -> After",
		"git merge-base HEAD BASE_BRANCH",
		"git diff --name-status MERGE_BASE_SHA",
	}
	for _, needle := range required {
		if !strings.Contains(prompt, needle) {
			t.Fatalf("scout prompt missing %q: %q", needle, prompt)
		}
	}
}

func TestExtractTranscriptVerdict(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		want     string
		wantFind bool
	}{
		{
			name:     "confirmed marker",
			input:    "# VERDICT: CONFIRMED\n\n## Reasoning\nok",
			want:     "confirmed",
			wantFind: true,
		},
		{
			name:     "rejected marker lower-case",
			input:    "   # verdict: rejected\nDetails...",
			want:     "rejected",
			wantFind: true,
		},
		{
			name:     "bracketed marker",
			input:    "# VERDICT: [CONFIRMED]\nEvidence",
			want:     "confirmed",
			wantFind: true,
		},
		{
			name:     "ignores quoted marker",
			input:    "> # VERDICT: CONFIRMED\n\nNo explicit marker here",
			want:     "",
			wantFind: false,
		},
		{
			name:     "no marker",
			input:    "I think this is a bug but forgot the header",
			want:     "",
			wantFind: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decision, ok := extractTranscriptVerdict(tc.input)
			if ok != tc.wantFind {
				t.Fatalf("expected found=%v, got %v (decision=%+v)", tc.wantFind, ok, decision)
			}
			if !ok {
				return
			}
			if decision.Verdict != tc.want {
				t.Fatalf("expected verdict %q, got %q", tc.want, decision.Verdict)
			}
			if decision.Reason == "" {
				t.Fatalf("expected non-empty reason")
			}
		})
	}
}

func TestBuildMultiViewIssueFinderPromptsIncludesDistinctFocuses(t *testing.T) {
	task := "https://github.com/org/repo/pull/123"
	analysisPath := "/workspace/change_analysis.md"

	prompts := buildMultiViewIssueFinderPrompts(task, analysisPath)
	if len(prompts) != 3 {
		t.Fatalf("expected 3 prompts, got %d", len(prompts))
	}

	for i, prompt := range prompts {
		required := []string{
			"Discovery View:",
			"Focus:",
			"Task: " + task,
			"Change Analysis at:",
			"Provide prioritized, actionable findings",
		}
		for _, needle := range required {
			if !strings.Contains(prompt, needle) {
				t.Fatalf("prompt[%d] missing %q", i, needle)
			}
		}
	}

	if prompts[0] == prompts[1] || prompts[1] == prompts[2] || prompts[0] == prompts[2] {
		t.Fatalf("expected distinct prompts, got duplicates")
	}
}

func TestExtractIssueCandidatesReturnsEmptyForNoIssuesSentinel(t *testing.T) {
	candidates := extractIssueCandidates("  No P0/P1 issues found  \n")
	if len(candidates) != 0 {
		t.Fatalf("expected no candidates for sentinel, got %v", candidates)
	}
}

func TestExtractIssueCandidatesSplitsIssueBlocks(t *testing.T) {
	report := strings.TrimSpace(`ISSUE: first
Details line 1

ISSUE: second
Details line 2
More details
`)

	candidates := extractIssueCandidates(report)
	if len(candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d: %#v", len(candidates), candidates)
	}
	if !strings.Contains(candidates[0], "ISSUE: first") {
		t.Fatalf("first candidate missing first issue: %q", candidates[0])
	}
	if !strings.Contains(candidates[1], "ISSUE: second") {
		t.Fatalf("second candidate missing second issue: %q", candidates[1])
	}
}

func TestExtractIssueCandidatesFallsBackToWholeReportWhenNoMarkers(t *testing.T) {
	report := "P0: something is wrong\n- details"
	candidates := extractIssueCandidates(report)
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate, got %d: %#v", len(candidates), candidates)
	}
	if candidates[0] != report {
		t.Fatalf("expected fallback candidate to equal report; got %q", candidates[0])
	}
}

func TestDedupeStringsPreservesOrder(t *testing.T) {
	in := []string{"a", "b", "a", "c", "b"}
	out := dedupeStringsPreserveOrder(in)
	if strings.Join(out, ",") != "a,b,c" {
		t.Fatalf("expected a,b,c; got %v", out)
	}
}
