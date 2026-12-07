import React, { CSSProperties } from 'react';

/**
 * This component represents a container in the bootstrap Grid layout
 */
export const Container: React.FC<React.PropsWithChildren<{
  className?: string;
  style?: CSSProperties;
}>> = ({ children, className, style }) => {
  const cn: string[] = ['container'];
  if (className) cn.push(className);
  return (
    <div className={cn.join(' ')} style={style}>
      {children}
    </div>
  );
};

/**
 * This component represents a Row in the bootstrap Grid layout
 */
export const Row: React.FC<React.PropsWithChildren<{
  className?: string;
  style?: CSSProperties;
  onClick?: () => void;
}>> = ({ children, className, style, onClick }) => {
  const cn: string[] = ['row'];
  if (className) cn.push(className);
  return (
    <div className={cn.join(' ')} style={style} onClick={onClick}>
      {children}
    </div>
  );
};

/**
 * A column in the bootstrap Grid layout
 * @param cols the number of columns wide (optional)
 */
export const Column: React.FC<React.PropsWithChildren<{
  cols?: number;
  colsXl?: number;
  right?: boolean;
  center?: boolean;
  truncate?: boolean;
  className?: string;
}>> = ({ cols, colsXl, right, center, truncate, children, className }) => {
  const cn: string[] = ['col'];
  if (cols) cn.push(`col-${cols}`);
  if (colsXl) cn.push(`col-xl-${colsXl}`);
  if (className) cn.push(className);
  if (right) cn.push('text-right');
  if (center) cn.push('text-center');
  if (truncate) cn.push('text-truncate');
  return <div className={cn.join(' ')}>{children}</div>;
};
