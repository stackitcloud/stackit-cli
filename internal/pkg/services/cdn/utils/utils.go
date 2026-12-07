package utils

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
)

func ParseJSONFlag[T any](p *print.Printer, cmd *cobra.Command, flagName string) (*T, error) {
	raw := flags.FlagToStringPointer(p, cmd, flagName)
	if raw == nil {
		return nil, nil
	}

	if strings.TrimSpace(*raw) == "null" {
		return nil, &errors.FlagValidationError{
			Flag:    flagName,
			Details: "invalid JSON: must not be null",
		}
	}

	var result T
	if err := json.Unmarshal([]byte(*raw), &result); err != nil {
		return nil, &errors.FlagValidationError{
			Flag:    flagName,
			Details: fmt.Sprintf("invalid JSON: %v", err),
		}
	}

	return &result, nil
}

func ParseGeofencing(p *print.Printer, geofencingInput []string) *map[string][]string { //nolint:gocritic // convenient for setting the SDK payload
	geofencing := make(map[string][]string)
	for _, in := range geofencingInput {
		firstSpace := strings.IndexRune(in, ' ')
		if firstSpace == -1 {
			p.Debug(print.ErrorLevel, "invalid geofencing entry (no space found): %q", in)
			continue
		}

		urlPart := in[:firstSpace]
		countriesPart := in[firstSpace+1:]
		geofencing[urlPart] = nil

		countries := strings.Split(countriesPart, ",")
		for _, country := range countries {
			country = strings.TrimSpace(country)
			geofencing[urlPart] = append(geofencing[urlPart], country)
		}
	}

	return &geofencing
}

func ParseOriginRequestHeaders(p *print.Printer, originRequestHeadersInput []string) *map[string]string { //nolint:gocritic // convenient for setting the SDK payload
	originRequestHeaders := make(map[string]string)
	for _, in := range originRequestHeadersInput {
		parts := strings.Split(in, ":")
		if len(parts) != 2 {
			p.Debug(print.ErrorLevel, "invalid origin request header entry (no colon found): %q", in)
			continue
		}

		originRequestHeaders[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}

	return &originRequestHeaders
}
