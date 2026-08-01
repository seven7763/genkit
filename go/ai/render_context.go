// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/firebase/genkit/go/internal/base"
)

// promptHistoryKey carries the messages passed to [Prompt.Execute] so that a
// prompt's own content functions can read them. The prompt is an action whose
// only input is the prompt input, so execution options cannot be threaded
// through the call directly.
//
// Prompt.Execute attaches these keys to a context used only for the Render
// call; the generation itself runs on the caller's original context so the
// values never reach tool handlers or prompts nested under the generate loop.
var promptHistoryKey = base.NewContextKey[[]*Message]()

// promptDocsOverrideKey marks that the execution supplies its own documents,
// telling buildRequest to skip a [WithDocsFn] whose result would be discarded.
var promptDocsOverrideKey = base.NewContextKey[bool]()

// withPromptDocsOverride returns ctx marked so that rendering skips the
// prompt's docs function.
func withPromptDocsOverride(ctx context.Context) context.Context {
	return promptDocsOverrideKey.NewContext(ctx, true)
}

// promptDocsOverridden reports whether the execution supplies its own
// documents.
func promptDocsOverridden(ctx context.Context) bool {
	return promptDocsOverrideKey.FromContext(ctx)
}

// withPromptHistory returns ctx carrying the messages supplied at execution
// time, for [HistoryFromContext] to return.
func withPromptHistory(ctx context.Context, messages []*Message) context.Context {
	return promptHistoryKey.NewContext(ctx, messages)
}

// HistoryFromContext returns the conversation history passed to
// [Prompt.Execute] via [WithMessages] or [WithMessagesFn], or nil if there is
// none.
//
// It is meant to be called from a prompt's own content functions, where it is
// the counterpart of the history argument the JS SDK hands to a messages
// resolver. A prompt that declares its own conversation takes responsibility
// for the history: its messages are the whole middle of the conversation, so
// the caller's messages are not appended on top and a function that wants them
// must read them here and return them. This is what makes it possible to
// summarize, truncate, or reorder history rather than only prepend to it. The
// other way to place them is [WithMessagesTemplate], whose template renders
// them at {{history}}. A prompt that declares no messages of its own has the
// caller's history used as the conversation directly.
//
// The returned slice is the caller's; treat it as read-only.
func HistoryFromContext(ctx context.Context) []*Message {
	return promptHistoryKey.FromContext(ctx)
}

// StateFromContext returns the session state attached to ctx, decoded into T.
//
// This is the same state that prompt templates reach as {{@state}}, made
// available to content functions such as [WithPromptFn]. It reports false when
// no state is attached, which is the case for any prompt rendered outside a
// session.
//
// State travels as JSON, so T needs to describe the shape the session stores
// rather than be its exact Go type. Code that already knows the session's
// concrete state type can use exp.SessionFromContext instead and skip the
// round trip.
func StateFromContext[T any](ctx context.Context) (T, bool, error) {
	var zero T

	state := base.PromptStateFromContext(ctx)
	if state == nil {
		return zero, false, nil
	}
	if typed, ok := state.(T); ok {
		return typed, true, nil
	}

	data, err := json.Marshal(state)
	if err != nil {
		return zero, true, fmt.Errorf("ai.StateFromContext: cannot encode session state of type %T: %w", state, err)
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		return zero, true, fmt.Errorf("ai.StateFromContext: cannot decode session state of type %T into %T: %w", state, zero, err)
	}
	return out, true, nil
}
