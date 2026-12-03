from pathlib import Path
import sys

path = Path(sys.argv[1])
source = path.read_text(encoding="utf-8-sig")

# FFDec exports this existing product callback as a statically typed Object
# call. Its importer rejects Object.init because that member is package-internal.
# Bracket access preserves the same runtime dispatch while avoiding static trait
# resolution during import; this is unrelated to panel 822 and keeps product UI
# initialization behavior intact.
product_init = "_core.view.getUI(ViewManager.PANEL_PRODUCT).init(param1);"
product_init_compat = '_core.view.getUI(ViewManager.PANEL_PRODUCT)["init"](param1);'
if product_init in source:
    source = source.replace(product_init, product_init_compat, 1)
    print("Applied dynamic dispatch compatibility for existing productInit callback.")
elif product_init_compat not in source:
    raise SystemExit("Could not locate the expected productInit call for safe FFDec compatibility patch.")

method = """
        public function onOpenWingFuncPanel(..._args):void
        {
            if (_core != null && _core.view != null)
            {
                var panel:Object = _core.view.getUI(ViewManager.PANEL_WING_FUNC);
                if (panel != null)
                {
                    panel.show();
                }
            }
        }

"""

if "onOpenWingFuncPanel" in source:
    if ("ViewManager.PANEL_WING_FUNC" in source
            and "_core.view.getUI" in source
            and "panel.show()" in source):
        print("Existing remote onOpenWingFuncPanel already opens panel 822; no patch needed.")
        raise SystemExit(0)
    raise SystemExit("A conflicting onOpenWingFuncPanel implementation already exists.")

needle = "class CallBack"
class_pos = source.find(needle)
if class_pos < 0:
    raise SystemExit("Could not find gameplay class CallBack.")

open_brace = source.find("{", class_pos + len(needle))
if open_brace < 0:
    raise SystemExit("Could not find CallBack opening brace.")

depth = 0
i = open_brace
state = "code"
quote = ""
class_close = -1

while i < len(source):
    ch = source[i]
    nxt = source[i + 1] if i + 1 < len(source) else ""

    if state == "line_comment":
        if ch == "\n":
            state = "code"
    elif state == "block_comment":
        if ch == "*" and nxt == "/":
            state = "code"
            i += 1
    elif state == "string":
        if ch == "\\":
            i += 1
        elif ch == quote:
            state = "code"
    else:
        if ch == "/" and nxt == "/":
            state = "line_comment"
            i += 1
        elif ch == "/" and nxt == "*":
            state = "block_comment"
            i += 1
        elif ch in ("'", '"'):
            state = "string"
            quote = ch
        elif ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth == 0:
                class_close = i
                break
    i += 1

if class_close < 0:
    raise SystemExit("Could not match CallBack closing brace.")

source = source[:class_close] + method + source[class_close:]
if source.count("onOpenWingFuncPanel") != 1:
    raise SystemExit("Callback insertion verification failed.")
if "ViewManager.PANEL_WING_FUNC" not in source or "panel.show()" not in source:
    raise SystemExit("Panel 822 opening implementation missing after insertion.")

path.write_text(source, encoding="utf-8")
print("Inserted remote onOpenWingFuncPanel -> ViewManager.PANEL_WING_FUNC (822).")
