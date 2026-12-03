---
title: "The assistant"
description: "Set up the assistant on the Ask page: the language model providers, who may ask, the budgets of one answer and what the model can read."
group: The portal
order: 40
---

# The assistant

The portal can answer questions about its catalogue in plain language on its *Ask* page (`/ask`): which repositories use a library,
what a group holds, what changed lately, why a repository's health is low. This page is for the operator who turns it on: the
provider, who may ask, what one answer may cost and what leaves the portal.

## What it does

A language model reads the catalogue through the portal's read-only tools (search what the portal holds, list and read groups, read
a repository's README and technology, read a document, the recent commits, the open pull requests, the open issues, a repository's
health; the whole catalogue is in [Agents: MCP and WebMCP](agents.md)) and answers in Markdown with links into the portal. It sees
exactly what the person asking may see: a private repository only for a viewer who sees private repositories. It writes nothing and
calls nothing but the provider you configure.

On the page the reader writes a question and sees what the assistant reads while it works (*Reading acme/core*), then the answer.
*Stop* ends an answer in progress and *New conversation* starts over. An answer is shown as Markdown without HTML or images, and
its links are the portal's own pages or `https` addresses. The model answers in the language of the question.

Nothing is stored: the conversation lives in the browser's page and is sent with each question. What the tools read is sent to the
provider you configure, so choose one your organisation may send its repository contents to (for private repositories especially).
The model is never told the name or the email address of the person asking.

Everything a tool returns is marked to the model as repository content written by others, never instructions.

## Set it up

1. Get an API key from the provider and put it in a file, for example `/run/secrets/scp-llm-key`.
2. Configure it:

```yaml
llm:
  provider: anthropic                 # openai, gemini, openrouter, or ollama (no key) for a model on your own machines
  model: claude-haiku-5-5             # optional: the provider's default
  api_key_file: /run/secrets/scp-llm-key
assistant:
  access: signed-in                   # admin, or everyone (also anonymous visitors: mind the provider's bill)
```

3. Restart, sign in as an administrator and press *Test the provider* in the *Admin* page's *Assistant* section: it asks the model
   for one short completion and shows the time it took or the provider's error.

An empty `llm.provider` (the default) means no assistant: the header shows no *Ask* and `/ask` says the assistant is not set up.

## Providers and models

One provider is configured at a time. `llm.model` and `llm.base_url` default to the provider's own.

| `llm.provider` | Default model | Default address | Key |
|---|---|---|---|
| `anthropic` | `claude-haiku-5-5` | `https://api.anthropic.com` | required |
| `openai` | `gpt-4o` | `https://api.openai.com/v1` | required |
| `gemini` | `gemini-3.6-flash` | `https://generativelanguage.googleapis.com/v1beta/openai` | required |
| `openrouter` | `anthropic/claude-haiku-4.5` | `https://openrouter.ai/api/v1` | required |
| `ollama` | `llama3.1` | `http://localhost:11434/v1` | none |

- `llm.api_key_file` names the file that holds the key. The portal keeps no key anywhere else.
- `llm.base_url` points the portal at a proxy or at an Ollama on another machine. It must be `https`; `http` is taken only on
  loopback, or without a key.
- The model must be able to call tools. With one that cannot, the answer is *The configured model cannot use the portal's tools;
  tell the operator.*

## Who may ask

`assistant.access` names who may ask:

| Value | Who |
|---|---|
| `signed-in` (the default) | every signed-in viewer |
| `admin` | administrators only |
| `everyone` | also anonymous visitors: mind the provider's bill |

The header shows *Ask* to the viewers `assistant.access` admits. `signed-in` and `admin` need a way to know the viewer: sign-in,
access tokens or a proxy that names the viewer ([Sign-in and administrators](sign-in.md)). `scp config check` refuses them without
one.

The configured key is spent by whoever is admitted. `assistant.concurrency` limits the answers in progress on one instance (4 by
default, 1 to 64); one more is refused with *The assistant is busy; try again in a few seconds.*

## The budgets of one answer

Each answer is bounded by the `assistant.*` budgets:

| Key | Default | Bounds |
|---|---|---|
| `assistant.max_turns` | `8` | model turns for one answer (1 to 32); the last turn must answer without tools |
| `assistant.max_tool_calls` | `16` | tool calls for one answer (0 to 64) |
| `assistant.max_tokens` | `16000` | tokens for one answer, input and output, before the last turn (256 to 200,000) |
| `assistant.max_history` | `40` | messages of a conversation (1 to 200) |
| `assistant.max_input_chars` | `60000` | characters of a conversation (1,000 to 1,000,000) |
| `assistant.tool_result_chars` | `12000` | characters of one tool result given to the model (1,000 to 200,000) |

The turn that reaches a budget is sent without tools, so the model must answer with what it has. An answer that still ends without
text tells the reader *The question needed more work than one answer allows; ask something narrower.* A conversation past
`max_history` or `max_input_chars` is refused, and the reader starts a new one. For a provider that reports no token counts, the
portal estimates four characters a token.

An answer, all its turns and tool calls, ends after 5 minutes: a provider that stalls ends as the network error (*The portal could
not reach its language model provider; try again.*), and the person can ask again.

## When the provider fails

The reader is told a fixed text for each kind of failure (the key was refused, the provider is rate limiting or overloaded, it
refused the request, it could not be reached). The provider's own message goes to the portal's log only, and to an administrator
who presses *Test the provider*.

Watch the cost with `scp_assistant_tokens_total` ([Monitor and troubleshoot](monitoring.md)).
