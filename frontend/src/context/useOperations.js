import { createContext, useContext } from 'react';
export const OperationsContext = createContext(null);
export function useOperations() {
  const ctx=useContext(OperationsContext);
  if (!ctx) throw new Error('useOperations requires OperationsProvider');
  return ctx;
}
