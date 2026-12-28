package tui

var listHelp = [][2]string{
	{"LIST", ""},
	{"j/k", "move"},
	{"g/G", "top / bottom"},
	{"^d/^u", "half page"},
	{"enter", "open"},
	{"a / e", "add / edit"},
	{"f/space", "finish (todo)"},
	{"u", "restore (done)"},
	{"p", "priority"},
	{"r / d", "recurring / due"},
	{"D", "delete"},
	{"/  esc", "filter / clear"},
	{"tab", "todo / done"},
	{"q", "quit"},
}

var taskHelp = [][2]string{
	{"OPEN TASK", ""},
	{"j/k", "next / previous"},
	{"/  n/N", "find / matches"},
	{"e  esc/q", "edit / back"},
	{"EDITOR (basic Vim motions)", ""},
	{"h j k l", "move"},
	{"w b e", "words"},
	{"0 ^ $ gg G", "jumps"},
	{"i a I A o O", "insert"},
	{"v V", "visual / line"},
	{"y d c x p P", "copy, cut, paste"},
	{"u  ^r", "undo / redo"},
	{"tab", "header fields"},
	{"esc", "normal, done/save"},
}

func helpCell(p [2]string) string {
	if p[1] == "" {
		return pad(bold+cURL+p[0]+rst+fgText, 31)
	}
	return cOrange + pad(p[0], 13) + fgText + pad(p[1], 18)
}

func (a *app) help() {
	var rows []string
	for i := range listHelp {
		rows = append(rows, "  "+helpCell(listHelp[i])+"  "+helpCell(taskHelp[i])+"  ")
	}
	a.ask = &popup{art: rows}
}

func (a *app) writing() bool {
	switch a.mode {
	case modeFilter, modeDue, modeAdd:
		return true
	case modeEdit:
		return a.form.input != nil || a.form.body.mode == insert || a.typing
	}
	return a.typing
}
