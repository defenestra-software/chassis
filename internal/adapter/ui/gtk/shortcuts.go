package gtk

import (
	"fmt"
	"html"

	gtklib "github.com/diamondburned/gotk4/pkg/gtk/v4"
	kit "gitlab.com/defenestra-software/go-adw-kit"
)

// %s slots take the translated titles in document order.
const shortcutsXML = `<?xml version="1.0" encoding="UTF-8"?>
<interface>
  <object class="GtkShortcutsWindow" id="shortcuts">
    <property name="modal">1</property>
    <child>
      <object class="GtkShortcutsSection">
        <property name="section-name">shortcuts</property>
        <child>
          <object class="GtkShortcutsGroup">
            <property name="title">%s</property>
            <child>
              <object class="GtkShortcutsShortcut">
                <property name="title">%s</property>
                <property name="accelerator">&lt;Control&gt;f</property>
              </object>
            </child>
            <child>
              <object class="GtkShortcutsShortcut">
                <property name="title">%s</property>
                <property name="accelerator">F5 &lt;Control&gt;r</property>
              </object>
            </child>
            <child>
              <object class="GtkShortcutsShortcut">
                <property name="title">%s</property>
                <property name="accelerator">&lt;Control&gt;question</property>
              </object>
            </child>
            <child>
              <object class="GtkShortcutsShortcut">
                <property name="title">%s</property>
                <property name="accelerator">&lt;Control&gt;q</property>
              </object>
            </child>
          </object>
        </child>
      </object>
    </child>
  </object>
</interface>
`

func showShortcutsDialog(parent *gtklib.Window) {
	titles := []any{
		kit.T("General"),
		kit.T("Search devices"),
		kit.T("Rescan devices"),
		kit.T("Keyboard shortcuts"),
		kit.T("Quit"),
	}
	for i, t := range titles {
		titles[i] = html.EscapeString(t.(string))
	}
	builder := gtklib.NewBuilderFromString(fmt.Sprintf(shortcutsXML, titles...))
	obj := builder.GetObject("shortcuts")
	if obj == nil {
		return
	}
	win := obj.Cast().(*gtklib.ShortcutsWindow)
	win.SetTransientFor(parent)
	win.Show()
}
