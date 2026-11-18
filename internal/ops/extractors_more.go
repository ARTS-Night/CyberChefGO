package ops

import (
	"context"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

// registerExtractorsMore installs the "Extractors" group of official
// operations: text/pattern extractors, structured-query extractors and the
// binary metadata extractors.
func registerExtractorsMore(reg *engine.Registry) {
	for _, op := range []struct {
		name        string
		description string
		ingredients []engine.Ingredient
		run         func([]byte, []any) ([]byte, error)
	}{
		{"Strings", "Extracts all strings from the input.", stringsIngredients(), extractorsMoreStrings},
		{"Extract IP addresses", "Extracts all IPv4 and IPv6 addresses.", ipIngredients(), extractorsMoreIPAddresses},
		{"Extract email addresses", "Extracts all email addresses from the input.", displayIngredients("Display total"), extractorsMoreEmails},
		{"Extract MAC addresses", "Extracts all Media Access Control (MAC) addresses from the input.", displayIngredients("Display total"), extractorsMoreMACs},
		{"Extract URLs", "Extracts Uniform Resource Locators (URLs) from the input.", displayIngredients("Display total"), extractorsMoreURLs},
		{"Extract domains", "Extracts fully qualified domain names.", append(displayIngredients("Display total"), extractorsMoreBool("Underscore (DMARC, DKIM, etc)", false)), extractorsMoreDomains},
		{"Extract file paths", "Extracts anything that looks like a Windows or UNIX file path.", filePathIngredients(), extractorsMoreFilePaths},
		{"Extract hashes", "Extracts potential hashes based on hash character length.", hashIngredients(), extractorsMoreHashes},
		{"XPath expression", "Extract XML using XPath paths, descendant steps, attributes, text, and simple predicates.", queryIngredients("XPath", "Result delimiter"), extractorsMoreXPath},
		{"JPath expression", "Extract JSON using JPath paths, wildcards, recursion, and simple filters.", queryIngredients("Query", "Result delimiter"), extractorsMoreJPath},
		{"Jsonata Query", "Query JSON using a subset of Jsonata paths, comparisons, sum, count, keys, and map.", []engine.Ingredient{extractorsMoreText("Query", "string")}, extractorsMoreJsonata},
		{"CSS selector", "Extract HTML using basic CSS selectors, descendant and child combinators.", queryIngredients("CSS selector", "Delimiter"), extractorsMoreCSS},
		{"Extract EXIF", "Extracts EXIF data from an image (JPEG, JPG, TIFF).", nil, extractorsMoreEXIF},
		{"Extract ID3", "Extracts ID3 metadata from an MP3 file.", nil, extractorsMoreID3},
		{"RAKE", "Rapid Keyword Extraction (RAKE): a domain-independent keyword extraction algorithm.", rakeIngredients(), extractorsMoreRAKE},
		{"Template", "Render a subset of Handlebars templates with JSON fields and each blocks.", []engine.Ingredient{extractorsMoreText("Template definition (.handlebars)", "")}, extractorsMoreTemplate},
	} {
		op := op
		register(reg, engine.Operation{
			ID:          catalog.ID(op.name),
			Name:        op.name,
			Category:    "Extractors",
			Description: op.description,
			Supported:   true,
			InputType:   "string",
			OutputType:  "string",
			Mode:        "materialize",
			Ingredients: op.ingredients,
			Runner:      extractorsMoreRunner(op.run),
		})
	}
}

// extractorsMoreRunner materializes the input for the whole-input extractors.
func extractorsMoreRunner(run func([]byte, []any) ([]byte, error)) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		data, err := materialize(ctx, in, env, materializeLimit)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out, err := run(data, args)
		if err != nil {
			return nil, err
		}
		return engine.FromBytes(out), nil
	}
}

func extractorsMoreBool(name string, value bool) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "boolean", Value: value}
}

func extractorsMoreNum(name string, value float64) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "number", Value: value}
}

func extractorsMoreOpt(name string, value string, options ...string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: value, Options: options}
}

func extractorsMoreStr(name string, value string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "string", Value: value}
}

func extractorsMoreText(name string, value string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "text", Value: value}
}

// displayIngredients is the common [display total, sort, unique] tail shared
// by most regex extractors.
func displayIngredients(totalName string) []engine.Ingredient {
	return []engine.Ingredient{
		extractorsMoreBool(totalName, false),
		extractorsMoreBool("Sort", false),
		extractorsMoreBool("Unique", false),
	}
}

func stringsIngredients() []engine.Ingredient {
	return []engine.Ingredient{
		extractorsMoreOpt("Encoding", "Single byte", "Single byte", "16-bit littleendian", "16-bit bigendian", "All"),
		extractorsMoreNum("Minimum length", 4),
		extractorsMoreOpt("Match", "[ASCII]",
			"[ASCII]", "Alphanumeric + punctuation (A)", "All printable chars (A)", "Null-terminated strings (A)",
			"[Unicode]", "Alphanumeric + punctuation (U)", "All printable chars (U)", "Null-terminated strings (U)"),
		extractorsMoreBool("Display total", false),
		extractorsMoreBool("Sort", false),
		extractorsMoreBool("Unique", false),
	}
}

func ipIngredients() []engine.Ingredient {
	return []engine.Ingredient{
		extractorsMoreBool("IPv4", true),
		extractorsMoreBool("IPv6", false),
		extractorsMoreBool("Remove local IPv4 addresses", false),
		extractorsMoreBool("Display total", false),
		extractorsMoreBool("Sort", false),
		extractorsMoreBool("Unique", false),
	}
}

func filePathIngredients() []engine.Ingredient {
	return []engine.Ingredient{
		extractorsMoreBool("Windows", true),
		extractorsMoreBool("UNIX", true),
		extractorsMoreBool("Display total", false),
		extractorsMoreBool("Sort", false),
		extractorsMoreBool("Unique", false),
	}
}

func hashIngredients() []engine.Ingredient {
	return []engine.Ingredient{
		extractorsMoreNum("Hash character length", 40),
		extractorsMoreBool("All hashes", false),
		extractorsMoreBool("Display Total", false),
	}
}

// queryIngredients builds the two-argument [query, delimiter] ingredient list.
func queryIngredients(queryName, delimiterName string) []engine.Ingredient {
	return []engine.Ingredient{
		extractorsMoreStr(queryName, ""),
		extractorsMoreStr(delimiterName, `\n`),
	}
}

func rakeIngredients() []engine.Ingredient {
	return []engine.Ingredient{
		extractorsMoreText("Word Delimiter (Regex)", `\s`),
		extractorsMoreText("Sentence Delimiter (Regex)", `\.\s|\n`),
		extractorsMoreText("Stop Words", rakeStopWords),
	}
}
