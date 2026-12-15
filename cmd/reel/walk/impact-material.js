// GameEntity exports the authored surface, role and part name. Match words
// in part names so e.g. "street" and "trail" don't imply tree and rail.
export function impactMaterial(role,name='',surface,fallback='stone'){
 if(surface)return surface
 if(role==='car')return 'metal'
 if(['player','clerk','resident','officer','courier','rival'].includes(role))return 'soft'
 const words=name.toLowerCase().replaceAll('_','-')
 if(/\b(robot|bot)\b/.test(words))return 'metal'
 if(/\b(human|person|character|pedestrian|villager|healer|pilot|adventurer|archer|scout|climber|knight|wizard|diver|astronaut|monk|ranger|nomad)\b/.test(words))return 'soft'
 if(/\b(stone|concrete|brick|rock|boulder)\b/.test(words))return 'stone'
 if(/\b(glass|crystal|window)\b/.test(words))return 'glass'
 if(/\b(rubber|tire|tyre|trampoline)\b/.test(words))return 'rubber'
 if(/\b(plastic|cone)\b/.test(words))return 'plastic'
 if(/\b(metal|steel|iron|lamp|light|lantern|rail|car|truck|bus|van|bike|motorcycle|hydrant|bollard|mailbox)\b/.test(words))return 'metal'
 if(/\b(wood|wooden|tree|log|bench|crate|table|fence|bridge|footbridge|sign|stand|newsstand|pallet|ladder|desk|bookcase)\b/.test(words))return 'wood'
 if(/\b(soft|fabric|canvas|sofa|pillow|cushion)\b/.test(words))return 'soft'
 return fallback
}
