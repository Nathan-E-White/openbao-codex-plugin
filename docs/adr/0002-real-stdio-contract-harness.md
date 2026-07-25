# Real stdio is the first MCP contract-test seam

**Status:** accepted

Issue 2 will use a one-shot, test-only MCP Contract Harness that starts the actual
launcher, creates disposable local preflight fixtures, completes the stdio MCP
lifecycle, and returns the observed public exchange. Its interface is
`Observe(fixture, invocation) → observed exchange`; it owns process cleanup,
newline-delimited framing, stdout-contamination detection, stderr capture, and
structured-result decoding. Tests assert only the Protocol Error or Public Result at
this real seam.

## Considered options

- Call the MCP facade directly with hand-built collaborators.
- Use a fake MCP client or launcher.
- Use a real one-shot stdio contract harness.

Direct or fake paths cannot establish protocol framing or stdout discipline and make
the public seam hypothetical. The selected harness concentrates lifecycle and framing
complexity in one deep test module, so every contract test gains the same leverage and
locality without asserting internal call order.
