// Build the scores once. Each layer uses seconds relative to the cue onset.
// Keep movement short and quiet, reserving longer tails for milestones.
const note=(hz,duration,gain,delay=0,to,wave='sine')=>
 (tone,noise,at,level)=>tone(hz,duration,{at:at+delay,level:gain*level,to,wave})
const air=(filter,duration,gain,delay=0,sweep,type='bandpass')=>
 (tone,noise,at,level)=>noise(duration,{at:at+delay,level:gain*level,filter,sweep,type})

const scores={
 drop:[note(310,.36,.055,0,88,'triangle'),air(440,.16,.018,.08,undefined,'lowpass')],
 talk:[note(430,.065,.032),note(570,.09,.027,.1),note(390,.07,.025,.24)],
 blast:[note(82,.42,.075,0,34),air(1300,.28,.045,0,170,'lowpass')],
 bow:[air(950,.31,.032,0,2500),note(480,.24,.018,.04,720,'triangle')],
 alert:[note(740,.16,.04),note(587,.2,.035,.22)],
 jump:[air(530,.14,.035,0,1800),note(175,.18,.034,0,475,'triangle')],
 land:[note(116,.15,.049,0,46),air(820,.12,.055,0,245,'lowpass'),air(1450,.06,.022,.028,560)],
 pickup:[note(659,.15,.045),note(988,.26,.035,.066),note(1976,.12,.008,.066)],
 finish:[note(392,.38,.04),note(494,.38,.035,.088),note(587,.4,.033,.176),
  note(784,.65,.04,.3),note(392,.58,.025,.3),note(1175,.47,.013,.31)],
 fail:[note(330,.24,.039,0,294,'triangle'),note(247,.28,.036,.15,220),note(165,.47,.042,.32,147)],
 checkpoint:[note(392,.22,.04),note(587,.24,.032,.075),note(784,.36,.024,.15)],
 enter:[air(770,.085,.038,0,320,'lowpass'),note(196,.115,.031),note(294,.19,.027,.065)],
 exit:[note(294,.12,.029),note(196,.17,.028,.065),air(570,.085,.035,.07,250,'lowpass')],
 swing:[air(680,.19,.065,0,3100),air(2200,.15,.045,.06,440),note(145,.12,.017,.035,70)],
 climb:[air(1600,.12,.045,0,580),note(146,.085,.023,.018,112,'triangle')],
 glide:[air(540,.58,.056,0,1650),air(1350,.48,.037,.13,600)],
 cast:[air(850,.31,.046,0,2400),note(294,.24,.03,0,880),note(880,.36,.019,.105)],
 hit:[note(135,.145,.057,0,54,'triangle'),air(1800,.095,.069,0,340,'lowpass')],
 select:[note(494,.085,.029),note(659,.13,.023,.043)],
 error:[note(196,.13,.03,0,176,'triangle'),note(165,.16,.027,.095,147,'triangle')],
 splash:[air(1100,.32,.085,0,420,'lowpass'),air(2100,.29,.056,.045,1050),
  note(310,.1,.018,.06,590),note(450,.08,.013,.137,790)],
 footstep:[note(93,.075,.016,0,52),air(640,.07,.029,0,300,'lowpass')],
 rustle:[air(2100,.135,.044,0,900),air(1200,.18,.031,.063,2400)],
 chime:[note(784,.57,.035),note(1571,.34,.012),note(1175,.48,.021,.095)],
 click:[note(740,.045,.022,0,490),air(2500,.034,.026)],
 boost:[note(79,.34,.052,0,242,'triangle'),air(480,.4,.075,0,2450,'lowpass'),air(1750,.25,.041,.1,640)]
}
export const cueNames=Object.freeze(Object.keys(scores))

export function playCue(name,tone,noise,at,level=1){
 if(typeof name!=='string'||!Number.isFinite(at)||at<0||!Number.isFinite(level)||level<=0)return false
 const key=name.toLowerCase()
 if(!Object.hasOwn(scores,key))return false
 for(const layer of scores[key])layer(tone,noise,at,Math.min(2,level))
 return true
}
