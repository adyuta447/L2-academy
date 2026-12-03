package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

const msgUserNotFound = "User not found."

var featureNames = map[string]string{
	models.FeatureMaterials: "learning materials", models.FeaturePractice: "practice", models.FeatureMockTest: "mock tests",
}

// AccessService decides what a user may open and records the grants an admin gives.
type AccessService struct {
	Store    *repositories.Store
	Now      func() time.Time
	Location *time.Location // the calendar "12 months" is counted in
}

// Require lets the user through when any running grant includes feature. Admins manage the content, so they pass.
func (s *AccessService) Require(ctx context.Context, user *models.User, feature string) error {
	if user.IsAdmin() {
		return nil
	}

	grants, err := s.Store.Users.ActiveGrants(ctx, user.ID, s.Now())
	if err != nil {
		return fmt.Errorf("load grants: %w", err)
	}
	for _, g := range grants {
		if slices.Contains(g.Scope(), feature) {
			return nil
		}
	}

	return &ForbiddenError{Message: "You do not have active access to " + featureNames[feature] + ".", Redirect: "/dashboard"}
}

// addMonths moves t by whole calendar months in loc. A day the target month does not have becomes its last day.
func addMonths(t time.Time, months int, loc *time.Location) time.Time {
	local := t.In(loc)
	out := local.AddDate(0, months, 0)
	if out.Day() != local.Day() { // AddDate overflowed into the following month
		out = out.AddDate(0, 0, -out.Day())
	}

	return out
}

// GrantInput is a grant as an admin enters it. Times are RFC3339 or datetime-local; StartsAt defaults to now.
type GrantInput struct {
	Kind      string
	Plan      *string
	ClassName *string
	Features  []string
	StartsAt  *string
	EndsAt    *string
}

func (s *AccessService) userExists(ctx context.Context, userID uint) error {
	if _, err := s.Store.Users.Find(ctx, userID); errors.Is(err, repositories.ErrNotFound) {
		return &NotFoundError{Message: msgUserNotFound}
	} else if err != nil {
		return fmt.Errorf("find user: %w", err)
	}

	return nil
}

// Grants lists every grant of a user.
func (s *AccessService) Grants(ctx context.Context, userID uint) ([]models.AccessGrant, error) {
	if err := s.userExists(ctx, userID); err != nil {
		return nil, err
	}

	return s.Store.Users.Grants(ctx, userID)
}

// Create records a subscription (scope and period as sold) or a private class (12 calendar months from its start).
func (s *AccessService) Create(ctx context.Context, userID uint, in GrantInput) (*models.AccessGrant, error) {
	if err := s.userExists(ctx, userID); err != nil {
		return nil, err
	}

	problems := ValidationError{}
	grant := models.AccessGrant{UserID: userID, Kind: in.Kind, StartsAt: s.Now(), Included: models.Features}
	if t := parseLocalTime("starts_at", in.StartsAt, s.Location, problems); t != nil {
		grant.StartsAt = *t
	}

	switch in.Kind {
	case models.GrantPrivateClass:
		grant.ClassName = blankToNil(in.ClassName)
		if grant.ClassName == nil {
			problems["class_name"] = "The class name field is required."
		}
		grant.EndsAt = addMonths(grant.StartsAt, models.PrivateClassMonths, s.Location)
	case models.GrantSubscription:
		grant.Plan = blankToNil(in.Plan)
		if grant.Plan == nil {
			problems["plan"] = "The plan field is required."
		}
		if in.Features != nil {
			grant.Included = in.Features
		}
		for _, f := range grant.Included {
			if !slices.Contains(models.Features, f) {
				problems["features"] = "The features must be among " + strings.Join(models.Features, ", ") + "."
			}
		}
		if len(grant.Included) == 0 {
			problems["features"] = "The features field is required."
		}
		end := parseLocalTime("ends_at", in.EndsAt, s.Location, problems)
		switch {
		case problems["ends_at"] != "":
		case end == nil:
			problems["ends_at"] = "The ends at field is required."
		case !end.After(grant.StartsAt):
			problems["ends_at"] = "The ends at must be after the starts at."
		default:
			grant.EndsAt = *end
		}
	default:
		problems["kind"] = "The selected kind is invalid."
	}
	if len(problems) > 0 {
		return nil, problems
	}
	grant.Included = grant.Scope()

	if err := s.Store.Users.CreateGrant(ctx, &grant); err != nil {
		return nil, fmt.Errorf("create grant: %w", err)
	}

	return &grant, nil
}

// Revoke ends a grant now; the record stays.
func (s *AccessService) Revoke(ctx context.Context, userID, grantID uint) error {
	err := s.Store.Users.EndGrant(ctx, userID, grantID, s.Now())
	if errors.Is(err, repositories.ErrNotFound) {
		return &NotFoundError{Message: "Access grant not found."}
	}

	return err
}
