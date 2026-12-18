import Svg, { Circle, Ellipse, Path, Rect } from 'react-native-svg'
import { c } from '@/lib/theme'

type P = { color: string; size?: number }
const props = (color: string) => ({ fill: 'none', stroke: color, strokeWidth: 1.8, strokeLinecap: 'round' as const, strokeLinejoin: 'round' as const })

export const IconHome = ({ color, size = 24 }: P) => (<Svg width={size} height={size} viewBox="0 0 24 24"><Path d="M3 11l9-7 9 7" {...props(color)} /><Path d="M5 10v10h14V10" {...props(color)} /></Svg>)
export const IconUsers = ({ color, size = 24 }: P) => (<Svg width={size} height={size} viewBox="0 0 24 24"><Circle cx="9" cy="8" r="3.5" {...props(color)} /><Path d="M2.5 20c.8-3.6 3.4-5.5 6.5-5.5s5.7 1.9 6.5 5.5M16 4.6a3.5 3.5 0 010 6.8M18.5 14.8c1.6.8 2.6 2.5 3 5.2" {...props(color)} /></Svg>)
export const IconPipeline = ({ color, size = 24 }: P) => (<Svg width={size} height={size} viewBox="0 0 24 24"><Rect x="3" y="4" width="5" height="16" rx="1.5" {...props(color)} /><Rect x="10" y="4" width="5" height="11" rx="1.5" {...props(color)} /><Rect x="17" y="4" width="4" height="7" rx="1.5" {...props(color)} /></Svg>)
export const IconDoc = ({ color, size = 24 }: P) => (<Svg width={size} height={size} viewBox="0 0 24 24"><Path d="M6 3h8l4 4v14H6z" {...props(color)} /><Path d="M14 3v4h4M9 12h6M9 16h6" {...props(color)} /></Svg>)
export const IconMore = ({ color, size = 24 }: P) => (<Svg width={size} height={size} viewBox="0 0 24 24"><Circle cx="5" cy="12" r="1.6" fill={color} /><Circle cx="12" cy="12" r="1.6" fill={color} /><Circle cx="19" cy="12" r="1.6" fill={color} /></Svg>)

export function Logo({ size = 40 }: { size?: number }) {
  return (
    <Svg width={size} height={size} viewBox="0 0 32 32" accessibilityLabel="Órbita">
      <Circle cx="16" cy="16" r="5" fill={c.sun} />
      <Ellipse cx="16" cy="16" rx="12" ry="6" fill="none" stroke={c.brandInk} strokeWidth="1.6" transform="rotate(-28 16 16)" />
      <Circle cx="26.2" cy="10.6" r="1.8" fill="#fff" />
    </Svg>
  )
}
