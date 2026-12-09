package winterm

import (
	"errors"
	"strings"
	"testing"

	"github.com/chase-horton/bootstrapper/internal/jsonc"
)

const settings = `{
    "$schema": "https://aka.ms/terminal-profiles-schema",
    // user comment
    "defaultProfile": "{2c4de342-38b7-51cf-b940-2309a097f518}",
    "profiles": {
        "defaults": {},
        "list": [
            { "name": "Windows PowerShell", "hidden": false },
            {
                "guid": "{2c4de342-38b7-51cf-b940-2309a097f518}",
                "name": "Ubuntu",
                "source": "Windows.Terminal.Wsl",
                "font": { "size": 11 },
                "fontFace": "Cascadia Mono", /* legacy */
            },
        ]
    },
    "actions": [ { "command": "paste", "keys": "ctrl+v" } ],
}`

const home = `\\wsl$\Ubuntu\home\me`

var want = Profile{Font: "FiraCode Nerd Font", StartingDirectory: home, Default: true}

func TestApply(t *testing.T) {
	out, changes, err := Apply([]byte(strings.Replace(settings, "{2c4de342-38b7-51cf-b940-2309a097f518}\",", "{other}\",", 1)), "ubuntu", want)
	if err != nil || len(changes) != 3 {
		t.Fatalf("changes=%v err=%v", changes, err)
	}
	s := string(out)
	for _, want := range []string{
		`"face": "FiraCode Nerd Font"`, `"size": 11`, `"ctrl+v"`,
		`"$schema": "https://aka.ms/terminal-profiles-schema"`,
		`"startingDirectory": "\\\\wsl$\\Ubuntu\\home\\me"`,
		`"defaultProfile": "{2c4de342-38b7-51cf-b940-2309a097f518}"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in\n%s", want, s)
		}
	}
	if strings.Contains(s, "fontFace") || strings.Contains(s, "Cascadia") {
		t.Error("legacy fontFace not removed")
	}
	if strings.Index(s, "$schema") > strings.Index(s, "defaultProfile") ||
		strings.Index(s, "profiles") > strings.Index(s, "actions") {
		t.Error("key order changed")
	}
	if strings.Count(s, "FiraCode") != 1 {
		t.Error("font set on a profile other than Ubuntu")
	}
	if _, err := jsonc.Parse(out); err != nil {
		t.Errorf("output doesn't parse: %v", err)
	}

	again, changes, err := Apply(out, "Ubuntu", want)
	if err != nil || len(changes) != 0 || string(again) != string(out) {
		t.Errorf("second run should change nothing: changes=%v err=%v", changes, err)
	}
	if _, _, err := Apply([]byte(settings), "Debian", want); !errors.Is(err, ErrNoProfile) {
		t.Errorf("missing distro: %v", err)
	}
}

func TestOldProfilesFormat(t *testing.T) {
	out, changes, err := Apply([]byte(`{"profiles": [{"name": "Ubuntu"}]}`), "Ubuntu", Profile{Font: "F", Default: true})
	if err != nil || len(changes) != 1 || !strings.Contains(string(out), `"face": "F"`) {
		t.Errorf("%s %v %v", out, changes, err) // no guid: default profile left alone
	}
}
