package collision

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io/fs"
)

type SWFCatalogEntry struct {
 MapID int `json:"map_id"`
 Width int `json:"width"`
 Height int `json:"height"`
 FlashHeight int `json:"flash_height"`
 Resource string `json:"resource"`
 CharacterID uint16 `json:"character_id"`
 SHA256 string `json:"sha256"`
 DecodedBytes int `json:"decoded_bytes"`
}

// LoadSWFCatalog loads verified original resources, sharing immutable masks
// between maps. Any invalid entry aborts the entire load.
func LoadSWFCatalog(source fs.FS, catalogPath string, resources fs.FS) (*Registry,error) {
 raw,err:=fs.ReadFile(source,catalogPath)
 if err!=nil{return nil,err}
 var entries []SWFCatalogEntry
 if err=json.Unmarshal(raw,&entries);err!=nil{return nil,err}
 if len(entries)==0{return nil,fmt.Errorf("empty collision catalog")}
 masks:=make(map[int]*Mask)
 type cached struct { entry SWFCatalogEntry; mask *Mask }
 cache:=make(map[string]cached)
 for _,e:=range entries {
  digest,err:=hex.DecodeString(e.Resource)
  if err!=nil || len(digest)!=16 || e.MapID<=0 || masks[e.MapID]!=nil || e.CharacterID==0 || e.Width<=0 || e.Height<=0 || e.FlashHeight<=0 || (e.Height!=e.FlashHeight && e.Height!=e.FlashHeight+1) {return nil,fmt.Errorf("invalid collision catalog entry for map %d",e.MapID)}
  if c,ok:=cache[e.Resource];ok {
   old:=c.entry; old.MapID=e.MapID
   if old!=e{return nil,fmt.Errorf("inconsistent shared resource %s",e.Resource)}
   masks[e.MapID]=c.mask
   continue
  }
  data,err:=fs.ReadFile(resources,e.Resource)
  if err!=nil{return nil,err}
  sum:=sha256.Sum256(data)
  if hex.EncodeToString(sum[:])!=e.SHA256{return nil,fmt.Errorf("collision hash mismatch for map %d",e.MapID)}
  m,err:=DecodeSWF(data,e.CharacterID,e.Width,e.Height)
  if err!=nil{return nil,fmt.Errorf("map %d: %w",e.MapID,err)}
  if e.DecodedBytes<len(m.data) || e.DecodedBytes-len(m.data)>1{return nil,fmt.Errorf("invalid catalog byte count for map %d",e.MapID)}
  cache[e.Resource]=cached{e,m}
  masks[e.MapID]=m
 }
 return NewRegistry(masks)
}
