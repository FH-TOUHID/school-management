const legacy=[['09:00','09:45'],['09:45','10:30'],['10:45','11:30'],['11:30','12:15'],['12:45','13:30']];
export function defaultRoutineTimes(period){const slot=legacy[Number(period)-1]||['',''];return {startTime:slot[0],endTime:slot[1]};}
export function routineTimes(entry){return entry.startTime||entry.endTime?{startTime:entry.startTime||'',endTime:entry.endTime||''}:defaultRoutineTimes(entry.period);}
function minute(value){if(typeof value!=='string'||!/^([01]\d|2[0-3]):[0-5]\d$/.test(value))return null;const [h,m]=value.split(':').map(Number);return h*60+m;}
export function routineDuration(start,end){const a=minute(start),b=minute(end);return a!==null&&b!==null&&b>a?b-a:null;}
export function routineTimeLabel(entry){const {startTime,endTime}=routineTimes(entry);return routineDuration(startTime,endTime)===null?'Time not set':`${startTime} – ${endTime}`;}
export function compareRoutineTime(a,b){return (minute(routineTimes(a).startTime)??1440)-(minute(routineTimes(b).startTime)??1440)||a.period-b.period;}
