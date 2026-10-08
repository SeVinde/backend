import { Group, Text } from '@mantine/core'

export function Logo({ size = 30, withText = true, suffix }: { size?: number; withText?: boolean; suffix?: string }) {
  return (
    <Group gap={10} wrap="nowrap">
      <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
        <rect width="64" height="64" rx="18" fill="var(--sv-acc, #0B7A55)" />
        <text
          x="32"
          y="45"
          textAnchor="middle"
          fontFamily="Geist, Inter, Arial, sans-serif"
          fontSize="40"
          fontWeight="700"
          fill="var(--mantine-color-body)"
        >
          s
        </text>
      </svg>
      {withText && (
        <Text fw={700} fz={size * 0.66} style={{ letterSpacing: -0.6 }}>
          sevinde
          {suffix && (
            <Text span c="dimmed" fw={500} fz={size * 0.45} ml={6}>
              {suffix}
            </Text>
          )}
        </Text>
      )}
    </Group>
  )
}
