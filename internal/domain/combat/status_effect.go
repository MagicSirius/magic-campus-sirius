// Open-sourced by BaoLT

// Status effect system for battle participants.
// Defines effect types, their behaviors, and tick processing.
// Matches client-side status effect constants from Battle.as.
package combat

import (
	"math"
	"math/rand"

	"mcgame-server/internal/domain/stats"
)

type StatusEffectType int

const (
	StatusNormal    StatusEffectType = 0
	StatusDefence   StatusEffectType = 1
	StatusDizzy     StatusEffectType = 10
	StatusConfusion StatusEffectType = 20
	StatusSleep     StatusEffectType = 30
	StatusPoison    StatusEffectType = 40
	StatusFire      StatusEffectType = 50
	StatusIce       StatusEffectType = 60
	StatusLight     StatusEffectType = 70
	StatusSilence   StatusEffectType = 80
	StatusRebellion StatusEffectType = 90
	StatusStone     StatusEffectType = 100
)

type StatusEffect struct {
	Type          StatusEffectType
	Duration      int
	Power         int
	SourceID      string
	StackCount    int
	BuffID        int
	StatModifiers []BuffStatModifier
}

func NewStatusEffect(effectType StatusEffectType, duration int, power int, sourceID string) *StatusEffect {
	return &StatusEffect{
		Type:       effectType,
		Duration:   duration,
		Power:      power,
		SourceID:   sourceID,
		StackCount: 1,
	}
}

func (e *StatusEffect) Tick() bool {
	e.Duration--
	return e.Duration <= 0
}

func (e *StatusEffect) IsExpired() bool {
	return e.Duration <= 0
}

func (e *StatusEffect) CanAct() bool {
	switch e.Type {
	case StatusDizzy, StatusSleep, StatusStone:
		return false
	default:
		return true
	}
}

func (e *StatusEffect) CanUseSkill() bool {
	switch e.Type {
	case StatusDizzy, StatusSleep, StatusStone, StatusSilence:
		return false
	default:
		return true
	}
}

func (e *StatusEffect) GetDamageOverTime(maxHP int) int {
	switch e.Type {
	case StatusPoison:
		return maxHP * 5 / 100
	case StatusFire:
		return e.Power
	default:
		return 0
	}
}

func (e *StatusEffect) GetSpeedModifier() float64 {
	switch e.Type {
	case StatusIce:
		return 0.5
	default:
		return 1.0
	}
}

func (e *StatusEffect) GetAccuracyModifier() float64 {
	switch e.Type {
	case StatusLight:
		return 0.7
	default:
		return 1.0
	}
}

func (e *StatusEffect) ToDTO() map[string]interface{} {
	return map[string]interface{}{
		"type":     int(e.Type),
		"duration": e.Duration,
		"power":    e.Power,
		"stacks":   e.StackCount,
	}
}

type StatusEffectManager struct {
	effects map[string][]*StatusEffect
}

func NewStatusEffectManager() *StatusEffectManager {
	return &StatusEffectManager{
		effects: make(map[string][]*StatusEffect),
	}
}

func (m *StatusEffectManager) AddEffect(participantID string, effect *StatusEffect) {
	if effect == nil {
		return
	}
	existing := m.effects[participantID]
	for _, e := range existing {
		sameEffect := e.Type == effect.Type
		if effect.BuffID > 0 || e.BuffID > 0 {
			sameEffect = effect.BuffID > 0 && effect.BuffID == e.BuffID
		}
		if sameEffect {
			if effect.Duration > e.Duration {
				e.Duration = effect.Duration
			}
			if effect.Power > e.Power {
				e.Power = effect.Power
			}
			if len(effect.StatModifiers) > 0 {
				e.StatModifiers = append([]BuffStatModifier(nil), effect.StatModifiers...)
			}
			e.StackCount++
			return
		}
	}
	m.effects[participantID] = append(existing, effect)
}

func (m *StatusEffectManager) RemoveEffect(participantID string, effectType StatusEffectType) {
	existing := m.effects[participantID]
	filtered := make([]*StatusEffect, 0)

	for _, e := range existing {
		if e.Type != effectType {
			filtered = append(filtered, e)
		}
	}

	m.effects[participantID] = filtered
}

func (m *StatusEffectManager) ClearEffects(participantID string) {
	delete(m.effects, participantID)
}

func (m *StatusEffectManager) GetEffects(participantID string) []*StatusEffect {
	return m.effects[participantID]
}

func (m *StatusEffectManager) ApplyStatModifiers(participant *Participant) *Participant {
	if participant == nil {
		return nil
	}
	computed := *participant
	if m == nil {
		return &computed
	}
	flat := make(map[int]float64)
	percent := make(map[int]float64)
	for _, effect := range m.effects[participant.ID] {
		if effect == nil {
			continue
		}
		for _, modifier := range effect.StatModifiers {
			if modifier.PropID <= 0 || modifier.Value == 0 {
				continue
			}
			if modifier.Percent {
				percent[modifier.PropID] += modifier.Value
			} else {
				flat[modifier.PropID] += modifier.Value
			}
		}
	}
	apply := func(propID, base int) int {
		value := float64(base) + flat[propID]
		value += value * percent[propID] / 100
		return int(math.Round(value))
	}
	computed.MaxHP = max(1, apply(1, participant.MaxHP))
	computed.MaxMP = max(0, apply(2, participant.MaxMP))
	computed.MaxSP = max(0, apply(3, participant.MaxSP))
	computed.Attack = max(0, apply(4, participant.Attack))
	computed.MagicAttack = max(0, apply(5, participant.MagicAttack))
	computed.Defense = max(0, apply(6, participant.Defense))
	computed.MagicDefense = max(0, apply(7, participant.MagicDefense))
	computed.Hit = max(0, apply(8, participant.Hit))
	computed.Dodge = max(0, apply(9, participant.Dodge))
	computed.Counter = max(0, apply(10, participant.Counter))
	computed.Speed = max(0, apply(11, participant.Speed))
	computed.Combo = max(0, apply(12, participant.Combo))
	computed.Critical = max(0, apply(13, participant.Critical))
	computed.PraDef = max(0, apply(14, participant.PraDef))
	computed.ResiDefy = max(0, apply(61, participant.ResiDefy))
	computed.ResiCritical = max(0, apply(31, participant.ResiCritical))
	computed.ReduceHurt1 = max(0, apply(15, participant.ReduceHurt1)+int(math.Round(flat[59]+percent[59])))
	computed.ReduceHurt2 = max(0, apply(16, participant.ReduceHurt2)+int(math.Round(flat[60]+percent[60])))
	computed.EnhPhyHurt = max(0, participant.EnhPhyHurt+int(math.Round(flat[62]+percent[62])))
	computed.EnhMagicHurt = max(0, participant.EnhMagicHurt+int(math.Round(flat[63]+percent[63])))

	// Keep the per-mille combat pipeline in sync with the legacy integer stats.
	// EffectiveStats is copied before mutation so one participant's temporary
	// buffs cannot leak into its persisted/base battle snapshot.
	effective := stats.NewEffectiveStats()
	for propID, value := range participant.EffStats.All() {
		effective.Set(propID, value)
	}
	effective.Set(stats.PropHP, int64(computed.MaxHP))
	effective.Set(stats.PropMP, int64(computed.MaxMP))
	effective.Set(stats.PropSP, int64(computed.MaxSP))
	effective.Set(stats.PropPhysAtk, int64(computed.Attack))
	effective.Set(stats.PropMagAtk, int64(computed.MagicAttack))
	effective.Set(stats.PropPhysDef, int64(computed.Defense))
	effective.Set(stats.PropMagDef, int64(computed.MagicDefense))
	effective.Set(stats.PropAccuracy, int64(computed.Hit))
	effective.Set(stats.PropDodge, int64(computed.Dodge))
	effective.Set(stats.PropCounter, int64(computed.Counter)*10)
	effective.Set(stats.PropSpeed, int64(computed.Speed))
	effective.Set(stats.PropCombo, int64(computed.Combo)*10)

	// Preserve fractional base attributes and apply modifiers once.
	baseStats := participant.EffStats.All()
	rateBase := func(id stats.PropID, fallback int64) int64 {
		if value, ok := baseStats[id]; ok {
			return value
		}
		return fallback
	}
	applyRate := func(id stats.PropID, propID int, fallback int64) int64 {
		value := float64(rateBase(id, fallback))/10 + flat[propID]
		value += value * percent[propID] / 100
		return max(0, int64(math.Round(value*10)))
	}

	effective.Set(stats.PropCritRate, applyRate(stats.PropCritRate, 13, int64(participant.Critical)*10))
	effective.Set(stats.PropDefy, applyRate(stats.PropDefy, 14, int64(participant.PraDef)*10))
	effective.Set(stats.PropMagDefy, rateBase(stats.PropMagDefy, int64(participant.PraMagDef)*10))
	effective.Set(stats.PropResistDefy, applyRate(stats.PropResistDefy, 61, int64(participant.ResiDefy)*10))
	effective.Set(stats.PropResistCrit, applyRate(stats.PropResistCrit, 31, int64(participant.ResiCritical)*10))
	effective.Set(stats.PropPhysDmgCut, applyRate(stats.PropPhysDmgCut, 15, int64(participant.ReduceHurt1)*10))
	effective.Set(stats.PropMagDmgCut, applyRate(stats.PropMagDmgCut, 16, int64(participant.ReduceHurt2)*10))
	effective.Set(stats.PropFinalPhysDmgUp, max(0, rateBase(stats.PropFinalPhysDmgUp, stats.PerMille+int64(participant.EnhPhyHurt)*10)+int64(math.Round((flat[62]+percent[62])*10))))
	effective.Set(stats.PropFinalMagDmgUp, max(0, rateBase(stats.PropFinalMagDmgUp, stats.PerMille+int64(participant.EnhMagicHurt)*10)+int64(math.Round((flat[63]+percent[63])*10))))
	effective.Set(stats.PropFinalPhysDmgDown, rateBase(stats.PropFinalPhysDmgDown, 0))
	effective.Set(stats.PropFinalMagDmgDown, rateBase(stats.PropFinalMagDmgDown, 0))
	for propID := 17; propID <= 68; propID++ {
		switch propID {
		case 31, 61, 62, 63:
			continue
		}
		if propID >= 21 && propID <= 22 || propID >= 24 && propID <= 29 || propID >= 33 && propID <= 33 || propID >= 35 && propID <= 51 {
			continue
		}
		if propID >= 64 && propID <= 68 {
			base := effective.Get(stats.PropID(propID))
			value := float64(base) + flat[propID] + float64(base)*percent[propID]/100
			effective.Set(stats.PropID(propID), int64(math.Round(value)))
			continue
		}
		if isPerMilleBuffProp(propID) {
			delta := flat[propID] + percent[propID]
			effective.Add(stats.PropID(propID), int64(math.Round(delta*10)))
			continue
		}
		base := effective.Get(stats.PropID(propID))
		value := float64(base) + flat[propID] + float64(base)*percent[propID]/100
		effective.Set(stats.PropID(propID), int64(math.Round(value)))
	}
	computed.EffStats = effective
	return &computed
}

func isPerMilleBuffProp(propID int) bool {
	switch propID {
	case 17, 18, 19, 20, 23, 30, 31, 32, 34, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63:
		return true
	default:
		return false
	}
}

func (m *StatusEffectManager) HasEffect(participantID string, effectType StatusEffectType) bool {
	for _, e := range m.effects[participantID] {
		if e.Type == effectType {
			return true
		}
	}
	return false
}

func (m *StatusEffectManager) CanAct(participantID string) bool {
	for _, e := range m.effects[participantID] {
		if !e.CanAct() {
			return false
		}
	}
	return true
}

func (m *StatusEffectManager) CanUseSkill(participantID string) bool {
	for _, e := range m.effects[participantID] {
		if !e.CanUseSkill() {
			return false
		}
	}
	return true
}

func (m *StatusEffectManager) GetSpeedModifier(participantID string) float64 {
	modifier := 1.0
	for _, e := range m.effects[participantID] {
		modifier *= e.GetSpeedModifier()
	}
	return modifier
}

func (m *StatusEffectManager) GetAccuracyModifier(participantID string) float64 {
	modifier := 1.0
	for _, e := range m.effects[participantID] {
		modifier *= e.GetAccuracyModifier()
	}
	return modifier
}

func (m *StatusEffectManager) ProcessTurnStart(participantID string, p *Participant) *TurnStartResult {
	result := &TurnStartResult{
		CanAct:       true,
		CanUseSkills: true,
		DamageTaken:  0,
		WokeUp:       false,
	}

	effects := m.effects[participantID]
	remaining := make([]*StatusEffect, 0)

	for _, e := range effects {
		if !e.CanAct() {
			result.CanAct = false
			result.BlockingEffect = e.Type
		}
		if !e.CanUseSkill() {
			result.CanUseSkills = false
		}

		dot := e.GetDamageOverTime(p.MaxHP)
		if dot > 0 {
			result.DamageTaken += dot
		}

		result.SpeedModifier *= e.GetSpeedModifier()
		result.AccuracyModifier *= e.GetAccuracyModifier()

		if !e.Tick() {
			remaining = append(remaining, e)
		}
	}

	m.effects[participantID] = remaining
	return result
}

func (m *StatusEffectManager) OnDamageTaken(participantID string, damage int) bool {
	effects := m.effects[participantID]
	wokeUp := false

	for _, e := range effects {
		if e.Type == StatusSleep && damage > 0 {
			e.Duration = 0
			wokeUp = true
		}
	}

	if wokeUp {
		m.RemoveEffect(participantID, StatusSleep)
	}

	return wokeUp
}

func (m *StatusEffectManager) GetConfusionTarget(battle *Battle, actorID string, intendedTargetID string) string {
	if !m.HasEffect(actorID, StatusConfusion) {
		return intendedTargetID
	}

	if rand.Float64() < 0.5 {
		actor := battle.GetParticipant(actorID)
		if actor != nil {
			allies := battle.GetAliveParticipants(actor.Side)
			if len(allies) > 0 {
				return allies[rand.Intn(len(allies))].ID
			}
		}
	}

	return intendedTargetID
}

func (m *StatusEffectManager) GetRebellionTarget(battle *Battle, actorID string, intendedTargetID string) string {
	if !m.HasEffect(actorID, StatusRebellion) {
		return intendedTargetID
	}

	allAlive := make([]*Participant, 0)
	for _, p := range battle.Participants {
		if p.IsAlive && p.ID != actorID {
			allAlive = append(allAlive, p)
		}
	}

	if len(allAlive) > 0 {
		return allAlive[rand.Intn(len(allAlive))].ID
	}

	return intendedTargetID
}

func (m *StatusEffectManager) GetAllEffectsDTO() map[string][]map[string]interface{} {
	result := make(map[string][]map[string]interface{})

	for pid, effects := range m.effects {
		dtos := make([]map[string]interface{}, len(effects))
		for i, e := range effects {
			dtos[i] = e.ToDTO()
		}
		result[pid] = dtos
	}

	return result
}

type TurnStartResult struct {
	CanAct           bool
	CanUseSkills     bool
	DamageTaken      int
	WokeUp           bool
	BlockingEffect   StatusEffectType
	SpeedModifier    float64
	AccuracyModifier float64
}

func NewTurnStartResult() *TurnStartResult {
	return &TurnStartResult{
		CanAct:           true,
		CanUseSkills:     true,
		SpeedModifier:    1.0,
		AccuracyModifier: 1.0,
	}
}

func GetStatusEffectName(effectType StatusEffectType) string {
	switch effectType {
	case StatusNormal:
		return "Normal"
	case StatusDefence:
		return "Defending"
	case StatusDizzy:
		return "Stunned"
	case StatusConfusion:
		return "Confused"
	case StatusSleep:
		return "Asleep"
	case StatusPoison:
		return "Poisoned"
	case StatusFire:
		return "Burning"
	case StatusIce:
		return "Frozen"
	case StatusLight:
		return "Blinded"
	case StatusSilence:
		return "Silenced"
	case StatusRebellion:
		return "Berserk"
	case StatusStone:
		return "Petrified"
	default:
		return "Unknown"
	}
}
