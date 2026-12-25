package main

import (
	"math"
	"math/rand"
)

const (
	CanvasW = 240.0
	CanvasH = 220.0
	OriginX = 120.0
	OriginY = 58.0 // height of feet from canvas bottom (so top-down Y = CanvasH - OriginY = 162)
)

func ProjectGround(x, y float64) (float64, float64) {
	return x, y * 0.42
}

func Clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func Frac(x float64) float64 {
	return x - math.Floor(x)
}

func WrapAngle(a float64) float64 {
	x := math.Mod(a, 2*math.Pi)
	if x > math.Pi {
		x -= 2 * math.Pi
	}
	if x < -math.Pi {
		x += 2 * math.Pi
	}
	return x
}

type Act string

const (
	ActIdle      Act = "idle"
	ActGaze      Act = "gaze"
	ActWalk      Act = "walk"
	ActRun       Act = "run"
	ActSit       Act = "sit"
	ActLoading   Act = "loading"
	ActSleep     Act = "sleep"
	ActWake      Act = "wake"
	ActLeftPaw   Act = "leftPaw"
	ActRightPaw  Act = "rightPaw"
	ActBothPaws  Act = "bothPaws"
	ActDrag      Act = "drag"
	ActFall      Act = "fall"
	ActPurr      Act = "purr"
	ActStretch   Act = "stretch"
	ActMeow      Act = "meow"
	ActRoll      Act = "roll"
)

var AllActs = []Act{
	ActIdle, ActGaze, ActWalk, ActRun, ActSit, ActLoading, ActSleep, ActWake,
	ActLeftPaw, ActRightPaw, ActBothPaws, ActDrag, ActFall, ActPurr, ActStretch, ActMeow, ActRoll,
}

func (a Act) Label() string {
	switch a {
	case ActIdle:
		return "待机"
	case ActGaze:
		return "16向追视"
	case ActWalk:
		return "漫步"
	case ActRun:
		return "小跑"
	case ActSit:
		return "等待"
	case ActLoading:
		return "思考检视"
	case ActSleep:
		return "打瞌睡"
	case ActWake:
		return "睡醒"
	case ActLeftPaw:
		return "左键轻点"
	case ActRightPaw:
		return "右键跳跃"
	case ActBothPaws:
		return "中键欢跃"
	case ActDrag:
		return "拖拽干活"
	case ActFall:
		return "摇晕了"
	case ActPurr:
		return "摸头贴贴"
	case ActStretch:
		return "伸懒腰"
	case ActMeow:
		return "气泡说话"
	case ActRoll:
		return "滚轮弹跳"
	default:
		return string(a)
	}
}

// Duration returns > 0 for one-shot actions, or 0 for continuous loop actions.
func (a Act) Duration() float64 {
	switch a {
	case ActLeftPaw, ActRightPaw:
		return 0.44
	case ActBothPaws:
		return 0.52
	case ActFall:
		return 2.4
	case ActPurr:
		return 2.0
	case ActStretch:
		return 1.25
	case ActWake:
		return 0.85
	case ActMeow:
		return 1.5
	default:
		return 0
	}
}

type Animator struct {
	Act         Act
	T           float64
	Time        float64
	TalkSeed    int
	Heading     float64 // math ground angle (+x right, +y up): 0 = right, +pi/2 = up, -pi/2 = down
	HasGaze     bool
	GazeHeading float64
	Phase       float64
	Gait        float64
	Held        bool
	RollAngle   float64
	RollSpeed   float64
	Loudness    float64
	IdleSeconds float64
}

func NewAnimator() *Animator {
	return &Animator{
		Act:         ActIdle,
		Heading:     -2.3,
		Gait:        1.3,
		RollSpeed:   5.0,
		Loudness:    0.7,
		IdleSeconds: 2.0,
	}
}

func (a *Animator) Finished() bool {
	d := a.Act.Duration()
	return d > 0 && a.T >= d
}

func (a *Animator) Play(act Act, restart bool) {
	if act == a.Act && !restart {
		return
	}
	a.Act = act
	a.T = 0
	if act == ActRoll {
		a.RollAngle = 0
	}
	if act == ActMeow || act == ActPurr {
		a.TalkSeed++
	}
}

func (a *Animator) Step(dt float64) {
	a.Time += dt
	d := a.Act.Duration()
	if a.Held && (a.Act == ActLeftPaw || a.Act == ActRightPaw || a.Act == ActBothPaws) && a.T > 0.16 {
		a.T = 0.16
	} else {
		a.T += dt
	}
	if d > 0 && a.T > d {
		a.T = d
	}
	a.Phase = Frac(a.Phase + a.Gait*dt)
	if a.Act == ActRoll {
		a.RollAngle += a.RollSpeed * dt
	}
	if a.Act == ActGaze {
		a.Heading = WrapAngle(a.Heading - dt*2.1)
		a.HasGaze = false
	}
}

// MouseSample uses y-up virtual coordinates (ScreenX, -ScreenY on Windows) so physics match macOS 1:1.
type MouseSample struct {
	X, Y        float64
	Left        bool
	Right       bool
	Other       bool
	LeftClicks  int
	RightClicks int
	OtherClicks int
	Scroll      float64
	HasVolume   bool
	Volume      float64
	Busy        bool
	Small       bool
}

type reversalSample struct {
	at    float64
	speed float64
}

type Follower struct {
	Anim       *Animator
	PosX, PosY float64
	Size       float64
	AllowSleep bool
	Shrink     float64
	Idle       float64
	Gap        float64
	Cue        Act

	hasLast       bool
	lastX, lastY  float64
	wanted        float64
	hasDown       bool
	downX, downY  float64
	dragging      bool
	scrollIdle    float64
	reversals     []reversalSample
	dirX, runX    float64
	runStart      float64
	clock         float64
	cooldown      float64
	nextStretch   float64
}

func NewFollower() *Follower {
	return &Follower{
		Anim:        NewAnimator(),
		PosX:        400,
		PosY:        -400,
		Size:        0.76,
		AllowSleep:  true,
		Shrink:      1.0,
		wanted:      -2.3,
		scrollIdle:  9.0,
		nextStretch: 14.0,
	}
}

func (f *Follower) Jump(x, y float64) {
	f.PosX, f.PosY = x, y
	f.lastX, f.lastY = x, y
	f.hasLast = true
}

func (f *Follower) Step(dt float64, m MouseSample) {
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	f.clock += dt
	f.cooldown -= dt
	f.Cue = ""

	fromX, fromY := m.X, m.Y
	if f.hasLast {
		fromX, fromY = f.lastX, f.lastY
	}
	f.lastX, f.lastY = m.X, m.Y
	f.hasLast = true

	dx := m.X - fromX
	dy := m.Y - fromY
	moved := math.Hypot(dx, dy)
	if moved > 0.6 {
		nudge := math.Atan2(dy, dx)
		if f.Anim.HasGaze {
			diff := WrapAngle(nudge - f.Anim.GazeHeading)
			f.Anim.GazeHeading = WrapAngle(f.Anim.GazeHeading + diff*(1-math.Exp(-22*dt)))
		} else {
			f.Anim.GazeHeading = nudge
			f.Anim.HasGaze = true
		}
	} else if f.Idle > 1.5 {
		f.Anim.HasGaze = false
	}

	wasIdle := f.Idle
	if moved > 0.5 || m.LeftClicks+m.RightClicks+m.OtherClicks > 0 || m.Scroll != 0 {
		f.Idle = 0
	} else {
		f.Idle += dt
	}
	if f.Idle < wasIdle {
		f.nextStretch = 12 + rand.Float64()*5
	}
	targetShrink := 1.0
	if m.Small {
		targetShrink = 0.62
	}
	f.Shrink += (targetShrink - f.Shrink) * (1 - math.Exp(-12*dt))
	k := f.Size * f.Shrink
	act := f.Anim.Act

	// Shake detection: quick left-right reversals distinguish gentle patting from violent shaking
	if dx != 0 {
		if dx*f.dirX < 0 {
			if math.Abs(f.runX) > 14 && f.clock-f.runStart < 0.6 {
				dur := math.Max(0.01, f.clock-f.runStart)
				f.reversals = append(f.reversals, reversalSample{at: f.clock, speed: math.Abs(f.runX) / dur})
			}
			f.runX = 0
			f.runStart = f.clock
		}
		if f.runX == 0 {
			f.runStart = f.clock - dt
		}
		f.runX += dx
		f.dirX = dx
	}
	kept := f.reversals[:0]
	for _, r := range f.reversals {
		if f.clock-r.at <= 1.3 {
			kept = append(kept, r)
		}
	}
	f.reversals = kept

	var shake Act
	if len(f.reversals) >= 5 && f.cooldown <= 0 && !m.Left {
		sum := 0.0
		for _, r := range f.reversals {
			sum += r.speed
		}
		avg := sum / float64(len(f.reversals))
		if avg > 1100 {
			shake = ActFall
		} else {
			shake = ActPurr
		}
		f.reversals = f.reversals[:0]
		f.cooldown = 3.0
	}

	const reach = 33.0
	paw := func(h float64) (float64, float64) {
		gx, gy := ProjectGround(math.Cos(h)*reach, math.Sin(h)*reach)
		return gx * k, gy*k - 1
	}

	toX, toY := m.X-f.PosX, m.Y-f.PosY
	dist := math.Hypot(toX, toY)
	if dist > 38*k {
		f.wanted = math.Atan2(toY/0.62, toX)
	} else if f.Idle > 0.35 && !m.Left && act != ActFall && act != ActPurr {
		if math.Cos(f.wanted) <= 0 {
			f.wanted = -2.35
		} else {
			f.wanted = -0.8
		}
	}

	locked := (act == ActFall || act == ActPurr) && !f.Anim.Finished()
	if !locked {
		turn := WrapAngle(f.wanted - f.Anim.Heading)
		maxTurn := dt * 13
		stepTurn := turn * (1 - math.Exp(-18*dt))
		if stepTurn > maxTurn {
			stepTurn = maxTurn
		} else if stepTurn < -maxTurn {
			stepTurn = -maxTurn
		}
		f.Anim.Heading = WrapAngle(f.Anim.Heading + stepTurn)
	}

	qx, qy := paw(f.Anim.Heading)
	goalX, goalY := m.X-qx, m.Y-qy
	ex, ey := goalX-f.PosX, goalY-f.PosY
	errDist := math.Hypot(ex, ey)
	f.Gap = dist

	speed := 0.0
	if !locked || dist > 260 {
		rate := 11.0
		if m.Left {
			rate = 22.0
		}
		fac := 1 - math.Exp(-rate*dt)
		f.PosX += ex * fac
		f.PosY += ey * fac
		speed = errDist * fac / dt
	}
	unit := 0.0
	if k > 1e-4 {
		unit = speed / k
	}

	f.Anim.Held = m.Left || m.Right || m.Other
	if m.LeftClicks > 0 {
		f.downX, f.downY = m.X, m.Y
		f.hasDown = true
	}
	if !m.Left {
		f.hasDown = false
		f.dragging = false
	} else if f.hasDown && math.Hypot(m.X-f.downX, m.Y-f.downY) > 6 {
		f.dragging = true
	}
	if m.Scroll != 0 {
		f.scrollIdle = 0
	} else {
		f.scrollIdle += dt
	}
	moving := unit > 26 || errDist > 9*k

	switch {
	case shake != "":
		if shake == ActFall {
			if math.Cos(f.Anim.Heading) <= 0 {
				f.Anim.Heading = -2.75
			} else {
				f.Anim.Heading = -0.4
			}
			f.wanted = f.Anim.Heading
		}
		f.Anim.Play(shake, true)
		f.Cue = shake
	case m.LeftClicks > 0:
		f.Anim.Play(ActLeftPaw, true)
		f.Cue = ActLeftPaw
	case m.RightClicks > 0:
		f.Anim.Play(ActRightPaw, true)
		f.Cue = ActRightPaw
	case m.OtherClicks > 0:
		f.Anim.Play(ActBothPaws, true)
		f.Cue = ActBothPaws
	case f.dragging:
		f.Anim.Play(ActDrag, false)
	case m.HasVolume:
		f.Anim.Loudness = m.Volume
		again := act == ActMeow
		f.Anim.Play(ActMeow, true)
		f.Cue = ActMeow
		if again {
			f.Anim.Step(0.13)
		}
	case act.Duration() > 0 && !f.Anim.Finished() && !(moving && (act == ActStretch || act == ActWake) && dist > 70*k):
		// let current one-shot finish
	case f.scrollIdle < 0.32 && (math.Abs(m.Scroll) > 0 || act == ActRoll):
		if act != ActRoll {
			f.Cue = ActRoll
		}
		f.Anim.Play(ActRoll, false)
	case moving:
		if act == ActSleep && f.Anim.T > 3 && dist < 90*k {
			f.Anim.Play(ActWake, false)
		} else {
			thresh := 260.0
			if act == ActRun {
				thresh = 190.0
			}
			if unit > thresh {
				f.Anim.Play(ActRun, false)
			} else {
				f.Anim.Play(ActWalk, false)
			}
		}
	case m.Busy:
		f.Anim.Play(ActLoading, false)
	case act == ActSleep && f.Idle < 0.1:
		f.Anim.Play(ActWake, false)
	case f.Idle > 40 && f.AllowSleep:
		f.Anim.Play(ActSleep, false)
	case f.Idle > 6:
		if f.Idle > f.nextStretch {
			f.nextStretch = f.Idle + 14 + rand.Float64()*10
			f.Anim.Play(ActStretch, true)
		} else {
			f.Anim.Play(ActSit, false)
		}
	default:
		f.Anim.Play(ActIdle, false)
	}

	if f.Anim.Act == ActRun {
		f.Anim.Gait = math.Min(3.4, math.Max(2.0, unit/120.0))
	} else {
		f.Anim.Gait = math.Min(2.6, math.Max(1.1, unit/55.0))
	}
	if m.Scroll != 0 {
		sgn := 1.0
		if m.Scroll > 0 {
			sgn = -1.0
		}
		f.Anim.RollSpeed = math.Max(4, math.Min(16, math.Abs(m.Scroll)*1.1+4)) * sgn
	}
	f.Anim.IdleSeconds = f.Idle
	f.Anim.Step(dt)
}
