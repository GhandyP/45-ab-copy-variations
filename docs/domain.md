# Copy variants domain

`internal/copyvariants` owns the input and generated-response contract. It uses only the Go standard library and does not depend on CLI or generation adapters.

## Brief input

`Brief` is a JSON object with `channel`, `locale`, `audience`, `objective`, `control`, `success_metric`, `variant_count`, `max_characters`, and `brand_rules`. `brand_rules` contains `tone` and `forbidden_terms`.

`ReadBrief(io.Reader)` accepts exactly one JSON object, followed only by JSON whitespace. It rejects non-object values, additional values or trailing data, unknown fields at either object level, and fields with incompatible JSON types. It validates the decoded brief before returning it. Decode and validation errors wrap `ErrInvalidBrief` and use controlled field/rule messages; they do not include input values or raw decoder/reader errors.

Brief validation rules:

- The required strings `channel`, `locale`, `audience`, `objective`, `control`, `success_metric`, and `brand_rules.tone` must contain a non-whitespace character. Their original values are not trimmed or rewritten.
- `channel` must be exactly `email_subject` in v1.
- `variant_count` must be from 2 through 5 inclusive.
- `max_characters` must be a positive integer.
- `brand_rules.forbidden_terms` may be empty, but each supplied term must contain a non-whitespace character.

## Draft validation

`ValidateDraft(Brief, Draft)` first validates the brief, then requires exactly `variant_count` variants. Every variant needs a nonblank ID, copy, and hypothesis. IDs must be unique by exact string equality. A copy's length is its Unicode code-point count (`utf8.RuneCountInString`), not its byte count or grapheme-cluster count, and must not exceed `max_characters`.

A variant copy is equivalent to the control when lowercasing both strings, trimming leading and trailing Unicode whitespace, and collapsing each internal run of Unicode whitespace to one ASCII space produces the same string. Equivalent copies are rejected. Variant copies must also be unique by that same normalized form, so both exact repeats and case/whitespace-equivalent copies are rejected. Neither comparison nor validation rewrites the original control or copy.

Each forbidden term is matched as a literal substring in the copy after applying Go's Unicode-aware `strings.ToLower` to both strings. Matching is case-insensitive; terms are not interpreted as regular expressions, trimmed, or whitespace-normalized. A match rejects the response.

Response validation errors wrap `ErrInvalidResponse`. They name only controlled fields and rules, never generated IDs, copy, hypotheses, or brief values.

## Service boundary

`Service{Generator, Model, Source}.Run(ctx, brief)` validates the brief before calling the generator and passes the same context and brief to it. It validates the returned `Draft` before creating a `Result`. Control, audience, and success metric are copied exactly from the brief; model and source come from service configuration. Every successful result has the constant `HumanReviewWarning`, which states that human review is required and hypotheses are not measured outcomes.

On any error, `Run` returns a zero `Result`. Invalid briefs and drafts retain their `errors.Is` classifications. Provider errors are replaced with a safe generic generation error; cancellation and deadline errors retain their standard `errors.Is` classifications with controlled messages. Raw provider errors are never included.

The generated hypotheses are hypotheses, not measured outcomes. Language quality, tone, truthfulness, and legal or brand compliance remain human responsibilities.
