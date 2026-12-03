package item

import "testing"

func TestWingHolePlan(t *testing.T) {
    for color, cap := range []int{2,2,2,3,5} {
        encoded := 0
        for i := 0; i < cap*2; i++ {
            p, err := ResolveWingHolePlan(color, encoded)
            want := ((i+2)/2)*10 + (i+1)/2
            if err != nil || p.Encoded != want || p.Feathers != []int{1,5,25,125,625}[i/2] || p.Silver != 50000 {
                t.Fatalf("color=%d step=%d plan=%+v err=%v",color,i,p,err)
            }
            encoded = p.Encoded
        }
        if _,err := ResolveWingHolePlan(color,encoded); err == nil { t.Fatal("accepted full wing") }
    }
}

func TestWingHolePlanInvalid(t *testing.T) {
    for _,v := range [][2]int{{-1,0},{5,0},{4,-1},{4,1},{4,20},{2,33},{4,66}} {
        if _,err := ResolveWingHolePlan(v[0],v[1]); err == nil { t.Fatalf("accepted invalid state %v",v) }
    }
}
