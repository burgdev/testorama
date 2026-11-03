package notify

// validate.go — write-time subscription validation (the API layer calls
// this before Create/Update; the router re-validates predicates
// defensively). Loud refusals at write time beat subscriptions that
// silently never fire.

import (
	"fmt"
	"strings"
	"unicode"
)

// Field caps (shape discipline; the DB has no length limits).
const (
	maxAudienceLen  = 256
	maxChannelLen   = 128
	maxRecipientLen = 512
	maxPredicateLen = 256
	maxProjectLen   = 128
)

// ValidateSubscription checks one subscription's full shape. Audience
// shape and event-type membership are enforced here because a typo'd
// audience or event type is the silent-never-fires failure the manifest
// loader refuses loudly on the plugin side.
func ValidateSubscription(sub *Subscription) error {
	sub.Audience = strings.TrimSpace(sub.Audience)
	if kind, rest, ok := strings.Cut(sub.Audience, ":"); !ok || sub.Audience == "" ||
		!(kind == "user" || kind == "group" || kind == "project") || rest == "" {
		return fmt.Errorf("audience %q must be user:<id>, group:<name> or project:<id>", sub.Audience)
	}
	if len(sub.Audience) > maxAudienceLen {
		return fmt.Errorf("audience longer than %d characters", maxAudienceLen)
	}
	sub.ProjectID = strings.TrimSpace(sub.ProjectID)
	if len(sub.ProjectID) > maxProjectLen {
		return fmt.Errorf("projectId longer than %d characters", maxProjectLen)
	}
	sub.EventType = strings.TrimSpace(sub.EventType)
	if sub.EventType != WildcardEvent && !subscribable(sub.EventType) {
		return fmt.Errorf("eventType %q is not subscribable (one of %s, or %q)",
			sub.EventType, strings.Join(SubscribableEvents, ", "), WildcardEvent)
	}
	sub.Channel = strings.TrimSpace(sub.Channel)
	if sub.Channel == "" {
		return fmt.Errorf("channel is required (the channel plugin id, e.g. testorama.email)")
	}
	if strings.ContainsAny(sub.Channel, " \t") || len(sub.Channel) > maxChannelLen {
		return fmt.Errorf("channel %q must be a single plugin id (space-free, ≤%d chars)", sub.Channel, maxChannelLen)
	}
	sub.Recipient = strings.TrimSpace(sub.Recipient)
	if len(sub.Recipient) > maxRecipientLen {
		return fmt.Errorf("recipient longer than %d characters", maxRecipientLen)
	}
	if err := ValidateRecipient(sub.Recipient); err != nil {
		return err
	}
	sub.Predicate = strings.TrimSpace(sub.Predicate)
	if len(sub.Predicate) > maxPredicateLen {
		return fmt.Errorf("predicate longer than %d characters", maxPredicateLen)
	}
	if _, err := ParsePredicate(sub.Predicate); err != nil {
		return err
	}
	sub.Digest = strings.TrimSpace(sub.Digest)
	if sub.Digest == "" {
		sub.Digest = DigestImmediate
	}
	if sub.Digest != DigestImmediate && sub.Digest != DigestPerRun && sub.Digest != DigestDaily {
		return fmt.Errorf("digest %q must be immediate, per-run or daily", sub.Digest)
	}
	if (sub.QuietStart < 0) != (sub.QuietEnd < 0) {
		return fmt.Errorf("quietStart and quietEnd must be set together (minutes since local midnight, -1 = none)")
	}
	if sub.QuietStart >= 0 && (sub.QuietStart > 1439 || sub.QuietEnd > 1439) {
		return fmt.Errorf("quiet hours must be minutes since local midnight (0–1439), got %d–%d",
			sub.QuietStart, sub.QuietEnd)
	}
	return nil
}

func subscribable(t string) bool {
	for _, s := range SubscribableEvents {
		if s == t {
			return true
		}
	}
	return false
}

// ValidateRecipient is the write-time injection gate on a subscription's
// recipient. The value is channel-generic (an email addr-spec today, a
// webhook URL tomorrow), but every channel grammar interpolates it into
// an envelope — a To: header, an RCPT argument, a request header — so
// the shapes that can SMUGGLE structure are refused here, whatever the
// channel: C0/C1 control characters (CRLF splits headers and SMTP/HTTP
// commands; NUL, DEL and friends have no address grammar), the Unicode
// line/paragraph separators (the CRLF trick in non-ASCII clothes), and
// whitespace (header folding + argument splitting). Non-ASCII beyond
// that stays channel-generic — the CHANNEL plugin owns its address
// grammar and refuses what it cannot carry (the email plugin requires
// an ASCII addr-spec at send; that refusal is terminal and audited).
// A recipient the plugin would refuse at send is still writable only
// when some future channel could accept it — injection shapes never
// are, in any channel.
func ValidateRecipient(recipient string) error {
	for _, r := range recipient {
		switch {
		case r < 0x20 || (r >= 0x7f && r <= 0x9f): // C0 + DEL + C1 (incl. NEL)
			return fmt.Errorf("recipient carries control character %q (CRLF/header/command injection)", r)
		case r == '\u2028' || r == '\u2029': // line/paragraph separator
			return fmt.Errorf("recipient carries line separator U+%04X", r)
		case unicode.IsSpace(r):
			return fmt.Errorf("recipient carries whitespace %q (no channel address grammar has room for it)", r)
		}
	}
	return nil
}
