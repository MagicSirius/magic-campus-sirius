#!/usr/bin/env python3
"""Patch FFDec-exported map UI classes to request server-backed map data."""
from pathlib import Path
import argparse
import re


def add_import(source):
    if "import com.qeedoo.game.event.GameDataEvent;" in source:
        return source
    match = re.search(r"^(\s*import com\.qeedoo\.game\.predef\.GamePredef;)\s*$", source, re.M)
    if not match:
        raise ValueError("GamePredef import not found")
    indent = re.match(r"\s*", match.group(1)).group(0)
    return source[:match.end()] + "\n" + indent + "import com.qeedoo.game.event.GameDataEvent;" + source[match.end():]


def add_after(source, anchor, addition, label):
    if addition.strip() in source:
        return source
    if anchor not in source:
        raise ValueError(label + ": insertion anchor not found")
    return source.replace(anchor, anchor + addition, 1)


def replace_method(source, signature, replacement, label):
    start = source.find(signature)
    if start < 0:
        raise ValueError(label + ": method not found")
    brace = source.find("{", start)
    depth, quoted, escaped = 0, False, False
    for i in range(brace, len(source)):
        c = source[i]
        if quoted:
            if escaped: escaped = False
            elif c == "\\": escaped = True
            elif c == '"': quoted = False
        elif c == '"': quoted = True
        elif c == "{": depth += 1
        elif c == "}":
            depth -= 1
            if depth == 0:
                return source[:start] + replacement.lstrip() + source[i + 1:]
    raise ValueError(label + ": unmatched method braces")


def patch_map_panel(path):
    s = add_import(path.read_text(encoding="utf-8-sig"))
    s = add_after(s, "private var _1722718208_player:Player;",
                  "\n      private var _waitingForMapData:Boolean = false;", "MapPanel state")
    handler = '''
      private function onMapDataReceived(_arg_1:GameDataEvent) : void
      {
         var _mapRows:Array = _core.data.gameData[GamePredef.TBL_MAP] as Array;
         if(!_mapRows || !_mapRows[_currentMapId])
         {
            return;
         }
         _core.data.removeEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_MAP,onMapDataReceived);
         _waitingForMapData = false;
         initView();
      }
'''
    if re.search(r"private\s+function\s+onMapDataReceived\s*\(", s):
        s = replace_method(s, "private function onMapDataReceived(", handler.strip(), "MapPanel handler")
    else:
        s = s.replace("override public function initView()", handler + "\n      override public function initView()", 1)
    replacement = '''      override public function initView() : void
      {
         if(!initialized)
         {
            addEventListener(FlexEvent.CREATION_COMPLETE,completeHandler);
            return;
         }
         if(_player == null)
         {
            _player = _core.player;
         }
         var _mapRows:Array = _core.data.gameData[GamePredef.TBL_MAP] as Array;
         if(!_mapRows || _mapRows.length == 0)
         {
            if(!_waitingForMapData)
            {
               _waitingForMapData = true;
               _core.data.addEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_MAP,onMapDataReceived);
               _core.data.getGameDataList(GamePredef.TBL_MAP);
            }
            return;
         }
         var _mapEntry:Object = _mapRows[_currentMapId];
         if(!_mapEntry)
         {
            return;
         }
         mc.mid = _currentMapId;
         mc.initView();
         mapName.text = _mapEntry.name;
      }'''
    s = replace_method(s, "override public function initView()", replacement, "MapPanel initView")
    path.write_text(s, encoding="utf-8")

def patch_tip_map(path):
    s = add_import(path.read_text(encoding="utf-8-sig"))
    if "import com.qeedoo.game.system.Core;" not in s:
        s = s.replace("import com.qeedoo.game.predef.GamePredef;", "import com.qeedoo.game.predef.GamePredef;\n    import com.qeedoo.game.system.Core;", 1)
    # FFDec exports can already contain one or both fields from an earlier
    # partially patched payload. Add only missing declarations and reject duplicates.
    for field, declaration in (
        ("_waitingForMapData", "        private var _waitingForMapData:Boolean = false;"),
        ("_pendingMapId", "        private var _pendingMapId:int = -1;"),
    ):
        count = len(re.findall(r"\bprivate\s+var\s+" + re.escape(field) + r"\b", s))
        if count > 1:
            raise ValueError(f"TipMap contains duplicate {field} declarations before patching")
        if count == 0:
            s = add_after(s, "private static var _watcherSetupUtil:IWatcherSetupUtil;", "\n" + declaration, "TipMap " + field)
    handler = '''
      private function onMapDataReceived(param1:GameDataEvent) : void
      {
         var _loc1_:Array = Core.getInstance().data.gameData[GamePredef.TBL_MAP] as Array;
         var _loc2_:Array = Core.getInstance().data.gameData[GamePredef.TBL_MAP_CREATURE] as Array;
         if(!_loc1_ || _loc1_.length == 0 || !_loc2_ || _loc2_.length == 0)
         {
            return;
         }
         Core.getInstance().data.removeEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_MAP,onMapDataReceived);
         Core.getInstance().data.removeEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_MAP_CREATURE,onMapDataReceived);
         _waitingForMapData = false;
         showMap(_pendingMapId);
      }
'''
    if re.search(r"private\s+function\s+onMapDataReceived\s*\(", s):
        s = replace_method(s, "private function onMapDataReceived(", handler.strip(), "TipMap handler")
    else:
        anchor = "      public function showMap("
        if anchor not in s:
            raise ValueError("TipMap event handler: insertion anchor not found")
        s = s.replace(anchor, handler + "\n" + anchor, 1)
    replacement = '''      public function showMap(param1:int = -1) : void
      {
         var _loc4_:Object = null;
         var _loc5_:Boolean = false;
         var _loc6_:int = 0;
         var _loc7_:Array = Core.getInstance().data.gameData[GamePredef.TBL_MAP] as Array;
         var _loc8_:Array = Core.getInstance().data.gameData[GamePredef.TBL_MAP_CREATURE] as Array;
         if(!_loc7_ || _loc7_.length == 0 || !_loc8_ || _loc8_.length == 0)
         {
            _pendingMapId = param1;
            if(!_waitingForMapData)
            {
               _waitingForMapData = true;
               Core.getInstance().data.addEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_MAP,onMapDataReceived);
               Core.getInstance().data.addEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_MAP_CREATURE,onMapDataReceived);
               Core.getInstance().data.getGameDataList(GamePredef.TBL_MAP);
               Core.getInstance().data.getGameDataList(GamePredef.TBL_MAP_CREATURE);
            }
            return;
         }
         var _loc2_:Object = _loc7_[param1];
         if(!_loc2_)
         {
            return;
         }
         super.show(_loc2_);
         vo.name = _loc2_.name;
         vo.description = _loc2_.info;
         vo.level = _loc2_.level;
         vo.type = _loc2_.safeFlag > 0 ? Language.TIPMAP_S[0] : Language.TIPMAP_S[1];
         vo.costVisible = !Boolean(_loc2_.safeFlag > 0);
         vo.btnVisible = true;
         var _loc3_:int = 1;
         for(_loc4_ in _loc8_)
         {
            if(Boolean(_loc8_[_loc4_]) && Boolean(_loc8_[_loc4_].mid == param1) && _loc8_[_loc4_].bossFlag == 0)
            {
               _loc5_ = true;
               _loc6_ = 1;
               while(_loc6_ < _loc3_)
               {
                  if(Boolean(vo["cre" + _loc6_]) && vo["cre" + _loc6_] == Number(_loc8_[_loc4_].cid))
                  {
                     _loc5_ = false;
                     break;
                  }
                  _loc6_++;
               }
               if(_loc5_)
               {
                  vo["cre" + _loc3_] = Number(_loc8_[_loc4_].cid);
                  _loc3_++;
               }
            }
         }
      }'''
    s = replace_method(s, "public function showMap(", replacement, "TipMap showMap")
    path.write_text(s, encoding="utf-8")

def patch_star_map(path):
    s = add_import(path.read_text(encoding="utf-8-sig"))
    s = add_after(s, "private var _core:Core = Core.getInstance();",
                  "\n      private var _waitingForWarMapData:Boolean = false;", "StarInstanceMap state")
    handler = '''
      private function onWarMapDataReceived(param1:GameDataEvent) : void
      {
         var _loc1_:Array = _core.data.gameData[GamePredef.TBL_WAR_MAP] as Array;
         if(!_loc1_ || _loc1_.length == 0)
         {
            return;
         }
         _core.data.removeEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_WAR_MAP,onWarMapDataReceived);
         _waitingForWarMapData = false;
         init();
      }
'''
    if re.search(r"private\s+function\s+onWarMapDataReceived\s*\(", s):
        s = replace_method(s, "private function onWarMapDataReceived(", handler.strip(), "StarInstanceMap handler")
    else:
        s = s.replace("private function init()", handler + "\n      private function init()", 1)
    replacement = '''      private function init() : void
      {
         var _loc1_:Array = _core.data.gameData[GamePredef.TBL_WAR_MAP] as Array;
         if(!_loc1_ || _loc1_.length == 0)
         {
            if(!_waitingForWarMapData)
            {
               _waitingForWarMapData = true;
               _core.data.addEventListener(GameDataEvent.DATA_RECIEVED + "_" + GamePredef.TBL_WAR_MAP,onWarMapDataReceived);
               _core.data.getGameDataList(GamePredef.TBL_WAR_MAP);
            }
            return;
         }
         var _loc2_:uint = 1;
         while(_loc2_ < 13)
         {
            if(_loc1_[_loc2_] != null)
            {
               this["starIns" + _loc2_].starName = _loc1_[_loc2_].name;
            }
            this["starIns" + _loc2_].level = selectedLevel;
            this["starIns" + _loc2_].resCode = ResManager.STAR_BUILDER_ARRAY[_loc2_];
            this["starIns" + _loc2_].enabled = true;
            _loc2_++;
         }
         starIns1.enabled = true;
         backImg.source = ResManager.hash(GamePredef.RES_STARRY_SKY);
         var _loc3_:uint = 300;
      }'''
    path.write_text(replace_method(s, "private function init()", replacement, "StarInstanceMap init"), encoding="utf-8")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", required=True, type=Path)
    root = parser.parse_args().root / "scripts/com/qeedoo/ui/view"
    files = {
        "MapPanel": root / "compDragable/MapPanel.as",
        "TipMap": root / "comp/TipMap.as",
        "StarInstanceMap": root / "comp/StarInstanceMap.as",
    }
    for name, path in files.items():
        if not path.is_file():
            raise SystemExit(f"Missing FFDec export {name}: {path}")
    patch_map_panel(files["MapPanel"])
    patch_tip_map(files["TipMap"])
    patch_star_map(files["StarInstanceMap"])
    required = {
        "MapPanel": ["GameDataEvent.DATA_RECIEVED", "getGameDataList(GamePredef.TBL_MAP)"],
        "TipMap": [
            "GameDataEvent.DATA_RECIEVED",
            "getGameDataList(GamePredef.TBL_MAP)",
            "getGameDataList(GamePredef.TBL_MAP_CREATURE)",
            "onMapDataReceived",
        ],
        "StarInstanceMap": ["GameDataEvent.DATA_RECIEVED", "getGameDataList(GamePredef.TBL_WAR_MAP)"],
    }
    for name, path in files.items():
        data = path.read_text(encoding="utf-8")
        missing = [token for token in required[name] if token not in data]
        if missing:
            raise SystemExit(f"{name} patch verification failed; missing: {missing}")
        print(f"PATCHED {name}: {path.stat().st_size:,} bytes")


if __name__ == "__main__":
    main()
