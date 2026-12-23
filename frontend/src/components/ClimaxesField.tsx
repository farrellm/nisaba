import { MenuItem, TextField } from '@mui/material'
import { climaxOptions, climaxesOrDefault } from '../lib/climaxes'

interface ClimaxesFieldProps {
  value: string
  max: number
  onChange: (value: string) => void
}

// ClimaxesField is the dropdown for a mode's climax count, offering 1 to the
// mode's maxClimaxes. The value is a string because it is stored as an ordinary
// block attribute.
export default function ClimaxesField({ value, max, onChange }: ClimaxesFieldProps) {
  return (
    <TextField
      select
      label="climaxes"
      value={climaxesOrDefault(value, max)}
      onChange={(e) => onChange(e.target.value)}
      sx={{ minWidth: 140 }}
    >
      {climaxOptions(max).map((n) => (
        <MenuItem key={n} value={n}>
          {n}
        </MenuItem>
      ))}
    </TextField>
  )
}
