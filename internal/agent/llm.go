package agent

import (
	"context"
)

// LLM interface will make sure the implementation of
// the llm we will use, can be replace and work the same.
type LLM interface {
	Run(cxt context.Context, request string) (string, error)
}
