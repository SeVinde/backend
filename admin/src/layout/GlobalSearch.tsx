import { Combobox, Kbd, TextInput, useCombobox } from '@mantine/core'
import { useHotkeys } from '@mantine/hooks'
import { IconSearch } from '@tabler/icons-react'
import { useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { searchOptions, type SearchOption } from '../lib/search'

export function GlobalSearch() {
  const navigate = useNavigate()
  const [value, setValue] = useState('')
  const inputRef = useRef<HTMLInputElement>(null)
  const combobox = useCombobox({ onDropdownClose: () => combobox.resetSelectedOption() })
  const options = searchOptions(value)

  useHotkeys([['mod+K', () => inputRef.current?.focus()]])

  const go = (opt: SearchOption | undefined) => {
    if (!opt) return
    navigate(opt.to)
    setValue('')
    combobox.closeDropdown()
    inputRef.current?.blur()
  }

  return (
    <Combobox store={combobox} onOptionSubmit={(val) => go(options.find((o) => o.value === val))} withinPortal>
      <Combobox.Target>
        <TextInput
          ref={inputRef}
          aria-label="Căutare globală"
          placeholder="ID anunț / utilizator, SV-…, email"
          leftSection={<IconSearch size={16} />}
          rightSection={<Kbd size="xs">⌘K</Kbd>}
          rightSectionWidth={48}
          radius="xl"
          value={value}
          onChange={(e) => {
            setValue(e.currentTarget.value)
            combobox.openDropdown()
            combobox.updateSelectedOptionIndex()
          }}
          onFocus={() => combobox.openDropdown()}
          onBlur={() => combobox.closeDropdown()}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && combobox.getSelectedOptionIndex() < 0) {
              e.preventDefault()
              go(options[0])
            }
          }}
          w="100%"
          maw={420}
        />
      </Combobox.Target>
      <Combobox.Dropdown hidden={options.length === 0}>
        <Combobox.Options>
          {options.map((o) => (
            <Combobox.Option value={o.value} key={o.value}>
              {o.label}
            </Combobox.Option>
          ))}
        </Combobox.Options>
      </Combobox.Dropdown>
    </Combobox>
  )
}
