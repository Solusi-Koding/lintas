import { IDN_PATH, NEIGHBOR_PATH, ROUTE_JAVA_NORTH, ROUTE_JAVA_SOUTH, ROUTE_SMG_YOG } from './naturalEarthData';

export { IDN_PATH, NEIGHBOR_PATH, ROUTE_JAVA_NORTH, ROUTE_JAVA_SOUTH, ROUTE_SMG_YOG };

// Natural Earth 50m coordinates matching xpedisi projection (94.5E..119.5E, 6.5N..9.6S -> 640x350),
// zoomed via SVG viewBox="255 245 275 102" directly onto Java, Sunda Strait, Madura & Bali.
export const POOL_COORDS = {
  'JKT-KNG': [316.0, 276.3],
  'JKT-BKS': [322.2, 278.4],
  'BDG-PST': [335.8, 291.7],
  'SMG-PND': [407.6, 292.8],
  'YOG-JMB': [406.3, 310.8],
  'SBY-WRU': [467.3, 299.1],
} as const;

export const CORRIDOR_JKT_BDG = 'M 316.0 276.3 Q 322.2 278.4 328.5 284.5 T 335.8 291.7';
export const CORRIDOR_BDG_YOG = 'M 335.8 291.7 Q 368.0 304.0 388.0 308.0 T 406.3 310.8';
export const CORRIDOR_SMG_SBY = 'M 407.6 292.8 Q 421.4 291.0 436.0 292.5 T 467.3 299.1';
