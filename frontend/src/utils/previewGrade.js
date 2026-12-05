export function previewGrade(mark) {
  if (mark>=80) return {letter:'A+',point:5};
  if (mark>=70) return {letter:'A',point:4};
  if (mark>=60) return {letter:'A-',point:3.5};
  if (mark>=50) return {letter:'B',point:3};
  if (mark>=40) return {letter:'C',point:2};
  if (mark>=33) return {letter:'D',point:1};
  return {letter:'F',point:0};
}
