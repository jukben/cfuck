// Package safety decides which commands are too dangerous to re-run
// automatically or to execute without explicit confirmation.
package safety

import "regexp"

type Matcher struct {
	deny    []*regexp.Regexp
	confirm []*regexp.Regexp
}

func compile(pats []string) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, 0, len(pats))
	for _, p := range pats {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, err
		}
		out = append(out, re)
	}
	return out, nil
}

func New(deny, confirm []string) (*Matcher, error) {
	d, err := compile(deny)
	if err != nil {
		return nil, err
	}
	c, err := compile(confirm)
	if err != nil {
		return nil, err
	}
	return &Matcher{deny: d, confirm: c}, nil
}

func anyMatch(res []*regexp.Regexp, s string) bool {
	for _, re := range res {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

func (m *Matcher) ShouldSkipRerun(cmd string) bool { return anyMatch(m.deny, cmd) }
func (m *Matcher) NeedsConfirm(cmd string) bool    { return anyMatch(m.confirm, cmd) }
