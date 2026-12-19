import { Text } from '@mantine/core';
import { IconChevronDown } from '@tabler/icons-react';
import { useId } from 'react';
import classes from './GroupCard.module.css';
import type { RiskRow } from './schemeExplanations';

export function SchemeDisclosure({ lead, details }: { lead: string; details: string }) {
  return (
    <details>
      <Text
        component="summary"
        size="sm"
        className={classes.summary}
        onMouseDown={(event) => {
          if (event.detail > 1) {
            event.preventDefault();
          }
        }}
      >
        <span>{lead}</span>
        <IconChevronDown size={18} className={classes.chevron} aria-hidden="true" />
      </Text>
      <Text size="sm" mt={4}>
        {details}
      </Text>
    </details>
  );
}

export function RiskPartsTable({ rows }: { rows: readonly RiskRow[] }) {
  const titleId = useId();

  return (
    <div>
      <p id={titleId} className={classes.sectionTitle}>
        Из чего риск
      </p>
      <table aria-labelledby={titleId} className={classes.parts}>
        <tbody>
          {rows.map(({ key, label, points }) => (
            <tr key={key} className={points === 0 ? classes.zero : undefined}>
              <td>{label}</td>
              <td>+{points}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
