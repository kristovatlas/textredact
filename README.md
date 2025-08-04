# textredact
A tool for redacting sensitive information, e.g. as input to a text-to-speech or LLM agent.

## Usage

```bash
% go run redact.go -config=config.txt -source=input.txt -output=output.txt -fuzzy=2
Substitution stats:
Substituted 'JohnDoe' 2 times
Substituted 'example.com' 1 times
Substituted 'PII' 1 times
Warning: word 'Did' fuzzy matches 'PII' (Levenshtein distance 2)
Warning: word 'secretpasword' fuzzy matches 'secretpassword' (Levenshtein distance 1)
Warning: word 'is' fuzzy matches 'PII' (Levenshtein distance 2)
Warning: word 'I' fuzzy matches 'PII' (Levenshtein distance 2)
Warning: word 'jondoe' fuzzy matches 'JohnDoe' (Levenshtein distance 1)
```