package character

// MilitaryRankThresholds lists the minimum merit for each rank, from Soldado
// through Marechal, as shown in the original military classification panel.
var militaryRankThresholds = [...]int64{
	1, 500, 1350, 2750, 5150, 9150, 15550, 25500, 40700,
	63300, 95850, 141900, 205800, 293150, 410900, 567750, 774150, 1043200,
}

// MilitaryRank returns zero for a character without merit, otherwise 1–18.
func MilitaryRank(merit int64) int {
	rank := 0
	for _, threshold := range militaryRankThresholds {
		if merit < threshold {
			break
		}
		rank++
	}
	return rank
}

// NextMilitaryMerit returns the next cumulative threshold, or zero at maximum.
func NextMilitaryMerit(merit int64) int64 {
	rank := MilitaryRank(merit)
	if rank == len(militaryRankThresholds) {
		return 0
	}
	return militaryRankThresholds[rank]
}
