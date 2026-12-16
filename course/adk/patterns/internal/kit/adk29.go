package kit

import "google.golang.org/adk/v2/model"

// Capabilities satisfies model.LLM from ADK Go v2.9.0 on: the interface gained this method after the examples
// were written (they targeted v2.5.0). The offline model declares nothing special.
func (m *Model) Capabilities() model.Capabilities { return model.Capabilities{} }
