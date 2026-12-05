import { createContext, useContext } from 'react';
export const SchoolContext = createContext(null);
export const uid = prefix => `${prefix}-${crypto.randomUUID()}`;
export function useSchool(){const c=useContext(SchoolContext);if(!c)throw new Error('SchoolProvider missing');return c;}
