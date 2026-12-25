package agentapi

import "testing"

func TestScriptAccessIsBoundToVersionedKey(t *testing.T) {
	for _, tc := range []struct {
		key                      Key
		skill, packaged, dynamic bool
	}{
		{SkillRun, true, false, false},
		{SkillScript, true, true, false},
		{SkillPython, true, true, true},
		{Key{Kind: SkillPython.Kind, Version: SkillPython.Version + 1}, false, false, false},
		{DocumentSkill("paper-import"), false, false, false},
		{DocumentConvert, false, false, false},
		{Key{}, false, false, false},
	} {
		a := tc.key.ScriptAccess()
		if tc.key.IsSkill() != tc.skill || a.Allows("run_script") != tc.packaged ||
			a.Allows("execute_python") != tc.dynamic || a.Allows("unknown") {
			t.Errorf("%+v: access %v", tc.key, a)
		}
	}
}
