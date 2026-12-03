from pathlib import Path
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

# FFDec appends the package marker to the package brace on the same line:
#     } //package ...
# The class close is the last standalone four-space-indented brace.
class_close = source.rfind("\n    }")
if class_close < 0:
    raise SystemExit("Could not identify CallBackGlobal class closing brace.")
source = source[:class_close] + "\n" + method + source[class_close:]

if "ViewManager.PANEL_WING_FUNC" not in source or "onOpenWingFuncPanel" not in source:
    raise SystemExit("Callback insertion verification failed.")
path.write_text(source, encoding="utf-8")
print("Injected onOpenWingFuncPanel -> ViewManager.PANEL_WING_FUNC (822).")
