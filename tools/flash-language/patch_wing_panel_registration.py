from pathlib import Path
import sys
import re

path = Path(sys.argv[1])
source = path.read_text(encoding="utf-8-sig")

if "SiriusWingFuncPanel_UIPropVO_i" in source:
    if "ViewManager.PANEL_WING_FUNC" in source and "WingFuncPanel" in source:
        print("Wing function panel 822 is already registered in PanelLayer.")
        raise SystemExit(0)
    raise SystemExit("Conflicting partial wing panel registration already exists.")

wing_import = "import com.qeedoo.ui.view.compDragable.WingFuncPanel;"
if wing_import not in source:
    # The SWF's embedded PanelLayer export can omit an import that exists in
    # the checked-in source. Restore the fully-qualified class import before
    # adding the descriptor; do not assume source and payload are identical.
    class_decl = source.find("public class PanelLayer")
    if class_decl < 0:
        raise SystemExit("Could not locate PanelLayer class declaration for import insertion.")
    source = source[:class_decl] + "    " + wing_import + "\n" + source[class_decl:]
    print("Restored missing WingFuncPanel import in the embedded PanelLayer export.")

# Insert into the actual array immediately before it is assigned to uiList.
match = re.search(r'(?m)^(\s*)(?:this\.)?uiList\s*=\s*(\w+)\s*;', source)
if not match:
    raise SystemExit("Could not locate local uiList assignment")
local = match.group(2)
# Ensure the local is declared as an Array before using push.
if not re.search(r'\bvar\s+' + re.escape(local) + r'\s*:\s*Array\b', source[:match.start()]):
    raise SystemExit("uiList local is not declared as Array: " + local)
source = source[:match.start()] + match.group(1) + local + ".push(_SiriusWingFuncPanel_UIPropVO_i());\n" + source[match.start():]
# Add the helper at class scope, before the final class and package braces.
closing = re.search(r'\}\s*\}\s*$', source)
if not closing:
    raise SystemExit("Could not locate PanelLayer class closing brace")
method_pos = closing.start()

helper = """
        // Restores the original wing function panel descriptor (ViewManager ID 822).
        // The class exists in the SWF, but the original PanelLayer omitted its UIPropVO,
        // so getUI(822) could never instantiate it.
        private function _SiriusWingFuncPanel_UIPropVO_i():UIPropVO
        {
            var vo:UIPropVO = new UIPropVO();
            vo.name = "Remodelação das asas";
            vo.cls = WingFuncPanel;
            vo.vid = ViewManager.PANEL_WING_FUNC;
            vo.initVisible = false;
            vo.createLater = false;
            vo.prop = {"dx":100, "dy":80};
            return vo;
        }

"""
source = source[:method_pos] + helper + source[method_pos:]

if source.count("SiriusWingFuncPanel_UIPropVO_i") != 2:
    raise SystemExit("Wing panel registration was not inserted exactly once into the method and UI list.")
if "vo.cls = WingFuncPanel;" not in source or "vo.vid = ViewManager.PANEL_WING_FUNC;" not in source:
    raise SystemExit("Wing panel descriptor is missing its class or view ID.")
if "_SiriusWingFuncPanel_UIPropVO_i()" not in source[source.find("function " + method_name):]:
    raise SystemExit("Wing panel descriptor is not part of PanelLayer.uiList.")

path.write_text(source, encoding="utf-8")
print("Registered WingFuncPanel as UI descriptor 822 in PanelLayer.")
