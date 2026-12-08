import argparse
import re
from pathlib import Path

p = argparse.ArgumentParser()
p.add_argument("source", type=Path)
p.add_argument("--check", action="store_true")
args = p.parse_args()
source = args.source.read_text(encoding="utf-8")
for imp in ["import com.qeedoo.game.view.ViewManager;","import com.adobe.crypto.MD5;"]:
    if imp not in source and not args.check:
        source = source.replace("import mx.controls.Alert;", "import mx.controls.Alert;\n    " + imp, 1)
for name in ("addWarSpriteGold", "addBattleSpriteGold"):
    pattern = r"(private function " + name + r"\(\):void\s*\{)"
    matches = list(re.finditer(pattern, source))
    if len(matches) != 1:
        raise SystemExit("Unexpected method count: " + name)
    start = matches[0].end()
    end = source.find("\n        private function ", start)
    # Stop at the next method declaration, including public accessors.
    next_method = re.search(r"\n\s*(?:public|private|protected|override)\s+(?:function|override)", source[start:])
    if next_method:
        end = start + next_method.start()
    body = source[start:end if end != -1 else len(source)]
    if 'unlockMoney' not in body and not args.check:
        source = source[:start] + """
            if (!_core.delPass)
            {
                var unlock:Function = function (password:String):void
                {
                    _core.remote.call("unlockMoney", null, MD5.hash(password));
                };
                _core.view.getUI(ViewManager.PANEL_INPUT).showInput(Language.DELETE_BY_PASS[0], Language.DELETE_BY_PASS[1], unlock);
                return;
            };
""" + source[start:]
    elif 'unlockMoney' not in body:
        raise SystemExit("Missing unlock: " + name)
    if args.check:
        for token in ("_core.delPass", "unlockMoney", "MD5.hash", "PANEL_INPUT", "showInput", "Alert.YES", "Alert.NO", 'remote.call("' + name + '"'):
            if token not in body:
                raise SystemExit("Missing " + token + " in " + name)
        if not body.index("unlockMoney") < body.index("Alert.YES"):
            raise SystemExit("Unlock must precede confirmation")
if not args.check:
    args.source.write_text(source, encoding="utf-8")
