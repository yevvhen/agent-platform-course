# AgentSystem workflow documents on this Platform (adk.declarative/v0.2)

A workflow agent is a kagent Agent on the Harness "workflow" whose system prompt is one AgentSystem
document. The harness image has no workflow-specific Go code: the document is the whole agent.
Unknown keys anywhere are errors. Always check a document with validate_agent_system before it is
applied, and with dry_run_agent_system when it has routes.

## Envelope
    apiVersion: adk.declarative/v0.2
    kind: AgentSystem
    agents:            # the first agent is the root
      - name: my_flow              # letters, digits, underscore; no dashes
        agent_class: Workflow      # or LlmAgent, SequentialAgent, ParallelAgent, LoopAgent
        description: one line
        nodes: [...]               # Workflow only
        edges: [...]               # Workflow only

An LlmAgent needs `model` and `instruction`. A Workflow needs `nodes` and `edges`.

## Nodes this harness can run
- llm    one model call. Fields: id, type: llm, model: <label>, instruction. It sees only its input.
- cel    routing and data shaping without a model. Fields: vars [{name, expr}],
         routes [{route: NAME, when: <CEL>}] (first match wins, otherwise DEFAULT),
         output: <CEL> (what the next node receives), state_delta: {key: <CEL>}.
         In CEL: `input` is the node's input, `vars.<name>` a var, `user.content` the user's message.
- agent  runs another agent of the document. join: waits for several branches. tool: a harness tool
         (read_file, write_file, list_files) or an MCP tool.
- Not available here: function and dynamic nodes (they need Go code in the image).

## Edges
    edges:
      - { from: START, to: classify }
      - { from: classify, to: route }
      - { from: route, to: answer, route: QUESTION }
      - { from: route, to: other, route: DEFAULT }
Rules the engine enforces: no cycle without a condition; two exclusive routes must not meet again on
a node that is not a join (keep each branch its own end); only one end node may produce output.

## Models
`model:` is a label, for example `reviewer`. Every label resolves to the Agent's ModelConfig, so the
Platform decides the model. `stub` is an offline model that echoes its input.

## A complete example (llm-router)
    apiVersion: adk.declarative/v0.2
    kind: AgentSystem
    agents:
      - name: llm_router
        agent_class: Workflow
        description: Classifies a message and routes it to a handler
        nodes:
          - id: classify
            type: llm
            model: reviewer
            instruction: |
              Answer with EXACTLY one word, lowercase: question, exclamation, or statement.
          - id: route
            type: cel
            vars:
              - name: label
                expr: input.trim().lowerAscii()
            routes:
              - route: QUESTION
                when: vars.label.startsWith('question')
              - route: EXCLAMATION
                when: vars.label.startsWith('exclamation')
            output: user.content
            state_delta:
              label: vars.label
          - id: answer_question
            type: llm
            model: reviewer
            instruction: Answer the question in at most three sentences.
          - id: react_exclamation
            type: llm
            model: reviewer
            instruction: Reply in one short sentence that acknowledges the feeling.
          - id: comment_statement
            type: llm
            model: reviewer
            instruction: Reply with one short, accurate remark.
        edges:
          - { from: START, to: classify }
          - { from: classify, to: route }
          - { from: route, to: answer_question, route: QUESTION }
          - { from: route, to: react_exclamation, route: EXCLAMATION }
          - { from: route, to: comment_statement, route: DEFAULT }

## The kagent Agent around a document
    apiVersion: api.kagent.dev/v1alpha3
    kind: Agent
    metadata: { name: my-flow, namespace: kagent }
    spec:
      harnessRef: { name: workflow }
      template:
        inline:
          description: one line
          modelConfig: { name: default-model-config }
          systemPrompt: |
            <the AgentSystem document, indented>
In the Platform repo a file components/agents/workflows/<name>.yaml holding only the document becomes
such an Agent named <name>.

## The tools of this server
- validate_agent_system: parses the document and builds its graph with the harness's own engine.
  Answers valid true, or the stage (parse or build) and the engine's message with the field path.
- dry_run_agent_system: one turn on an offline model. Give `input`; give `model_reply` to make every
  model call answer with that text (for example the label a classifier should return), otherwise each
  model echoes its input. Answers the nodes that ran, in order, and the final text. Run it once per
  route: it is the only check for a wrong CEL expression on a route.
