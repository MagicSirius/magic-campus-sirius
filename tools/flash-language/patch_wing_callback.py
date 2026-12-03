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

# FFDec exports the package closing brace at the end of the file. Insert
# immediately before the final class brace, tolerating blank lines and CRLF.
package_close = source.rfind("\n}")
if package_close < 0:
    raise SystemExit("Could not identify ActionScript package closing brace.")
class_close = source.rfind("\n    }", 0, package_close)
if class_close < 0:
    raise SystemExit("Could not identify CallBackGlobal class closing brace.")

source = source[:class_close] + "\n" + method + source[class_close:]
if "ViewManager.PANEL_WING_FUNC" not in source or "onOpenWingFuncPanel" not in source:
    raise SystemExit("Callback insertion verification failed.")
path.write_text(source, encoding="utf-8")
print("Injected onOpenWingFuncPanel -> ViewManager.PANEL_WING_FUNC (822).")
