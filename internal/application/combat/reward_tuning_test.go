package combat

import (
 "math"
 "testing"
)

func TestApplyRewardMultiplier(t *testing.T) {
 tests:=[]struct{name string;value int64;multiplier float64;want int64}{
  {"double",100,2,200},{"half",100,0.5,50},{"zero",0,2,0},{"invalid",100,math.NaN(),100},{"cap",100,20,1000},
 }
 for _,tt:=range tests {t.Run(tt.name,func(t *testing.T){if got:=applyRewardMultiplier(tt.value,tt.multiplier);got!=tt.want{t.Fatalf("got %d want %d",got,tt.want)}})}
}
func TestApplyDropMultiplier(t *testing.T) {
 tests:=[]struct{name string;rate int;multiplier float64;want int}{
  {"double",1000,2,2000},{"half",1000,0.5,500},{"cap",40000,2,50000},{"zero",0,5,0},{"invalid",1000,math.Inf(1),1000},
 }
 for _,tt:=range tests {t.Run(tt.name,func(t *testing.T){if got:=applyDropMultiplier(tt.rate,tt.multiplier);got!=tt.want{t.Fatalf("got %d want %d",got,tt.want)}})}
}
