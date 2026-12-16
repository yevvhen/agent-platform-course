package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func example(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", name))
	require.NoError(t, err)
	return string(data)
}

func TestValidateAcceptsTheShippedExamples(t *testing.T) {
	for _, name := range []string{"llm-router.yaml", "writer-critics.yaml"} {
		res := validateDocument(t.Context(), example(t, name))
		require.True(t, res.Valid, "%s: %s %s", name, res.Stage, res.Error)
		require.NotEmpty(t, res.Root)
	}
}

func TestValidateNamesTheStageAndTheReason(t *testing.T) {
	res := validateDocument(t.Context(), "apiVersion: adk.declarative/v0.2\nkind: AgentSystem\nagents:\n  - name: a\n    agent_class: LlmAgent\n    nope: 1\n")
	require.False(t, res.Valid)
	require.Equal(t, "parse", res.Stage)
	require.Contains(t, res.Error, "nope")

	// Two exclusive routes that meet again: well-formed, refused by the engine when the graph is built.
	res = validateDocument(t.Context(), `apiVersion: adk.declarative/v0.2
kind: AgentSystem
agents:
  - name: converge
    agent_class: Workflow
    nodes:
      - { id: pick, type: cel, routes: [{ route: A, when: "input == 'a'" }], output: input }
      - { id: left, type: llm, model: stub, instruction: left }
      - { id: right, type: llm, model: stub, instruction: right }
      - { id: end, type: llm, model: stub, instruction: end }
    edges:
      - { from: START, to: pick }
      - { from: pick, to: left, route: A }
      - { from: pick, to: right, route: DEFAULT }
      - { from: left, to: end }
      - { from: right, to: end }
`)
	require.False(t, res.Valid)
	require.Equal(t, "build", res.Stage, res.Error)
}

func TestDryRunFollowsTheRouteTheModelReplyPicks(t *testing.T) {
	doc := example(t, "llm-router.yaml")
	res := dryRunDocument(t.Context(), doc, "What is a namespace?", "question")
	require.True(t, res.Valid, "%s %s", res.Stage, res.Error)
	require.Contains(t, res.Ran, "answer_question")
	require.NotContains(t, res.Ran, "react_exclamation")

	res = dryRunDocument(t.Context(), doc, "Wow!", "something else")
	require.True(t, res.Valid, "%s %s", res.Stage, res.Error)
	require.Contains(t, res.Ran, "comment_statement")
}

func TestOversizedDocumentIsRefused(t *testing.T) {
	res := validateDocument(t.Context(), string(make([]byte, maxDocumentBytes+1)))
	require.False(t, res.Valid)
	require.Equal(t, "parse", res.Stage)
}
