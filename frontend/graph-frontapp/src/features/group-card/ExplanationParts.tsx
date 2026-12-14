import { Text } from '@mantine/core';
import { IconChevronDown } from '@tabler/icons-react';
import classes from './GroupCard.module.css';

export type RiskRow = {
  readonly key: string;
  readonly label: string;
  readonly points: number;
};

export function SchemeDisclosure({ lead, details }: { lead: string; details: string }) {
  return (
    <details>
      <Text component="summary" size="sm" className={classes.summary}>
        <span>{lead}</span>
        <IconChevronDown size={18} className={classes.chevron} aria-hidden="true" />
      </Text>
      <Text size="sm" mt={4}>
        {details}
      </Text>
    </details>
  );
}

export function RiskPartsTable({ rows, titleId }: { rows: readonly RiskRow[]; titleId: string }) {
  return (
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
  );
}
