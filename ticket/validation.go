package ticket

import (
	"fmt"
	"strings"
)

const (
	priorityField           = "priority"
	tagsField               = "tags"
	acceptanceCriteriaField = "acceptance_criteria"
	depsField               = "deps"
	requiredMessage         = "required"
)

// Validate checks a ticket for required fields and valid values.
// It returns a slice of ValidationErrors describing every detected problem.
// An empty slice means the ticket is valid.
//
// NOTE: Validate reports problems but does not mutate t. Tag whitespace is
// normalised for duplicate detection only — it is not stripped from the
// stored value. Callers that accept user input should normalise before
// persisting (e.g. strings.TrimSpace on each tag).
func Validate(t Ticket) []ValidationError { //nolint:gocritic // hugeParam: Ticket is the canonical read-only API unit; pointer semantics would require nil guards and change the call-site contract
	var errs []ValidationError

	if t.ID == "" {
		errs = append(errs, ValidationError{Field: "id", Message: requiredMessage})
	} else if idErr := ValidateID(t.ID); idErr != nil {
		errs = append(errs, *idErr)
	}

	if strings.TrimSpace(t.Title) == "" && !t.TitleDerived {
		errs = append(errs, ValidationError{Field: "title", Message: requiredMessage})
	}

	if t.Type == "" {
		errs = append(errs, ValidationError{Field: "type", Message: requiredMessage})
	} else if !IsValidType(t.Type) {
		errs = append(errs, ValidationError{Field: "type", Message: "unknown type: " + t.Type})
	}

	if t.Status != "" && !isValidStatus(t.Status) {
		errs = append(errs, ValidationError{
			Field:   "status",
			Message: "unknown status: " + string(t.Status),
		})
	}

	if t.Priority < 0 {
		errs = append(errs, ValidationError{Field: priorityField, Message: "must be >= 0"})
	}

	seen := make(map[string]bool, len(t.Tags))
	for i, tag := range t.Tags {
		normalized := strings.TrimSpace(tag)
		if normalized == "" {
			errs = append(errs, ValidationError{Field: tagsField, Message: fmt.Sprintf("item %d is empty", i)})
		}
		if seen[normalized] {
			errs = append(errs, ValidationError{Field: tagsField, Message: "duplicate tag: " + normalized})
		}
		seen[normalized] = true
	}

	for i, ac := range t.AcceptanceCriteria {
		if strings.TrimSpace(ac) == "" {
			errs = append(errs, ValidationError{Field: acceptanceCriteriaField, Message: fmt.Sprintf("item %d is empty", i)})
		}
	}

	return errs
}

// ValidateNew validates user-supplied fields on a not-yet-stored ticket.
// It skips the ID check because IDs are store-assigned.
// Returns the first validation error encountered (fail-fast).
func ValidateNew(t *Ticket) error {
	if t == nil {
		return fmt.Errorf("ValidateNew: nil ticket")
	}
	for _, e := range Validate(*t) {
		if e.Field == "id" {
			continue
		}
		return &e
	}
	return nil
}

// ValidateID checks that a ticket ID conforms to the required format:
// lowercase alphanumeric characters and hyphens only, non-empty.
// Returns a *ValidationError if the ID is invalid, or nil if it is valid.
func ValidateID(id string) *ValidationError {
	if id == "" {
		return &ValidationError{Field: "id", Message: "empty"}
	}
	for _, c := range id {
		if !isValidIDChar(c) {
			return &ValidationError{
				Field:   "id",
				Message: "invalid character in ID: must be lowercase alphanumeric with hyphens",
			}
		}
	}
	return nil
}

// ValidateTicketSchedulingFields checks fields used for dependency resolution and scheduling.
// It returns errors for self-references, duplicate dependencies, and parent/dep overlaps.
func ValidateTicketSchedulingFields(t Ticket) []ValidationError { //nolint:gocritic // hugeParam: Ticket is the canonical read-only API unit; pointer semantics would require nil guards and change the call-site contract
	var errs []ValidationError

	seen := make(map[string]bool, len(t.Deps))
	for _, dep := range t.Deps {
		if seen[dep] {
			errs = append(errs, ValidationError{
				Field:   depsField,
				Message: "duplicate dependency: " + dep,
			})
		}
		seen[dep] = true

		if dep == t.ID {
			errs = append(errs, ValidationError{
				Field:   depsField,
				Message: "ticket cannot depend on itself",
			})
		}

		if t.Parent != "" && dep == t.Parent {
			errs = append(errs, ValidationError{
				Field:   depsField,
				Message: "parent ticket should not also be listed as a dependency",
			})
		}
	}

	return errs
}

// isValidStatus reports whether s is a known Status constant.
func isValidStatus(s Status) bool {
	switch s {
	case StatusOpen, StatusReady, StatusInProgress, StatusBlocked, StatusClosed,
		StatusPending, StatusClaimed, StatusImplementing, StatusVerifying,
		StatusUnderReview, StatusRepairPending, StatusHeld, StatusDone, StatusFailed:
		return true
	default:
		return false
	}
}

// isValidIDChar reports whether c is an allowed character in a ticket ID.
func isValidIDChar(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-'
}
