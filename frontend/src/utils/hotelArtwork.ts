export interface ArtworkPalette {
  bg: string;
  accent: string;
  accentLight: string;
  label: string;
}

const PALETTES: ArtworkPalette[] = [
  { bg: 'linear-gradient(135deg, #2C3E50 0%, #4CA1AF 100%)', accent: '#FF385C', accentLight: 'rgba(255,255,255,0.22)', label: 'Lakefront Retreat' },
  { bg: 'linear-gradient(135deg, #432371 0%, #FAAE7B 100%)', accent: '#FFD166', accentLight: 'rgba(255,255,255,0.20)', label: 'Sunset Boutique' },
  { bg: 'linear-gradient(135deg, #134E5E 0%, #71B280 100%)', accent: '#E9F5EC', accentLight: 'rgba(255,255,255,0.18)', label: 'Garden Escape' },
  { bg: 'linear-gradient(135deg, #8E2DE2 0%, #4A00E0 100%)', accent: '#F8D49A', accentLight: 'rgba(255,255,255,0.20)', label: 'City Suite' },
  { bg: 'linear-gradient(135deg, #C33764 0%, #1D2671 100%)', accent: '#FFE0B5', accentLight: 'rgba(255,255,255,0.18)', label: 'Heritage Palace' },
  { bg: 'linear-gradient(135deg, #B24592 0%, #F15F79 100%)', accent: '#FFFFFF', accentLight: 'rgba(255,255,255,0.22)', label: 'Modern Luxury' },
  { bg: 'linear-gradient(135deg, #0F2027 0%, #2C5364 100%)', accent: '#F59E0B', accentLight: 'rgba(255,255,255,0.16)', label: 'Hilltop View' },
  { bg: 'linear-gradient(135deg, #D38312 0%, #A83279 100%)', accent: '#FFF3E0', accentLight: 'rgba(255,255,255,0.20)', label: 'Royal Stay' },
];

export function getHotelPalette(hotelId: number): ArtworkPalette {
  const index = Math.abs(hotelId) % PALETTES.length;
  return PALETTES[index];
}
