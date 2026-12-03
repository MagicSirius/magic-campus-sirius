from pathlib import Path
import re
import sys

path = Path(sys.argv[1])
source = path.read_text(encoding="utf-8-sig")
method = """
        public function onOpenWingFuncPanel(..._args):void
        {
            if (_core != null && _core.view != null)
            {
                _core.view.getUI(ViewManager.PANEL_WING_FUNC).show();
            }
        }

"""
if "onOpenWingFuncPanel" in source:
    raise SystemExit("Callback already exists; refusing to inject a duplicate.")
# Insert immediately before the final class/package closing braces. The exported
# ActionScript has package { class { ... } }, so anchor to the last class close.
matches = list(re.finditer(r"\n    }\s*\n}", source))
if not matches:
    raise SystemExit("Could not identify CallBackGlobal class closing brace.")
match = matches[-1]
source = source[:match.start()] + "\n" + method + source[match.start():]
if "ViewManager.PANEL_WING_FUNC" not in source or "onOpenWingFuncPanel" not in source:
    raise SystemExit("Callback insertion verification failed.")
path.write_text(source, encoding="utf-8")
print("Injected onOpenWingFuncPanel -> ViewManager.PANEL_WING_FUNC (822).")
