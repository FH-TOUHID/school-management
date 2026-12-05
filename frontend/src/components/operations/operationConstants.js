export const days = [{n:0,label:'Sunday',short:'Sun'},{n:1,label:'Monday',short:'Mon'},{n:2,label:'Tuesday',short:'Tue'},{n:3,label:'Wednesday',short:'Wed'},{n:4,label:'Thursday',short:'Thu'}];
export const periods = [
  {id:1,label:'Period 1',time:'09:00 – 09:45'},
  {id:2,label:'Period 2',time:'09:45 – 10:30'},
  {id:3,label:'Period 3',time:'10:45 – 11:30'},
  {id:4,label:'Period 4',time:'11:30 – 12:15'},
  {id:5,label:'Period 5',time:'12:45 – 13:30'},
];
export const dateDisplay = date => {if(!date)return '—';const d=new Date(date+'T12:00:00');return Number.isNaN(d.getTime())?date:d.toLocaleDateString('en-BD',{month:'short',day:'numeric',year:'numeric'});};
