import { Box, Group, Loader, Stack, Text } from '@mantine/core';
import { useId, type ReactNode } from 'react';
import type { Group as GroupDetails, GroupItem } from '@/api/client';
import { AddressRiskParts, AddressSummary } from '@/features/group-card/AddressExplanation';
import { ChainRiskParts, ChainSummary } from '@/features/group-card/ChainExplanation';
import { FarmRiskParts, FarmSummary } from '@/features/group-card/FarmExplanation';
import { RingRiskParts, RingSummary } from '@/features/group-card/RingExplanation';
import { GroupNotFound, type useGroupDetails } from '@/features/group-card/useGroupDetails';
import { ErrorNotice } from '@/shared/ErrorNotice';
import { RiskBadge, StatusBadge } from '@/shared/GroupBadges';
import { formatDecidedAtUtc, formatEventRangeUtc } from '@/shared/dates';
import { schemeLabels } from '@/shared/groupLabels';
import { formatWholeRub } from '@/shared/money';
import classes from './GroupCard.module.css';

function Fact({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className={classes.fact}>
      <small>{label}</small>
      <span>{value}</span>
    </div>
  );
}

function assertNever(value: never): never {
  throw new Error(`Unexpected scheme: ${String(value)}`);
}

function getSchemeContent(group: GroupDetails, riskTitleId: string) {
  const { accounts_count, span_minutes } = group.features;

  switch (group.scheme) {
    case 'farm': {
      const features = group.features.farm;
      const risk = group.risk_parts.farm;
      return {
        clientsCount: features?.clients_count,
        summary: features && risk ? <FarmSummary features={features} risk={risk} /> : null,
        riskParts:
          features && risk ? (
            <FarmRiskParts
              features={features}
              risk={risk}
              spanMinutes={span_minutes}
              titleId={riskTitleId}
            />
          ) : null,
      };
    }
    case 'address': {
      const features = group.features.address;
      const risk = group.risk_parts.address;
      return {
        clientsCount: features?.clients_count,
        summary: features && risk ? <AddressSummary /> : null,
        riskParts:
          features && risk ? (
            <AddressRiskParts
              features={features}
              risk={risk}
              spanMinutes={span_minutes}
              titleId={riskTitleId}
            />
          ) : null,
      };
    }
    case 'chain': {
      const features = group.features.chain;
      const risk = group.risk_parts.chain;
      return {
        clientsCount: undefined,
        summary: features && risk ? <ChainSummary /> : null,
        riskParts:
          features && risk ? (
            <ChainRiskParts
              features={features}
              risk={risk}
              spanMinutes={span_minutes}
              titleId={riskTitleId}
            />
          ) : null,
      };
    }
    case 'ring': {
      const features = group.features.ring;
      const risk = group.risk_parts.ring;
      return {
        clientsCount: undefined,
        summary: features && risk ? <RingSummary /> : null,
        riskParts:
          features && risk ? (
            <RingRiskParts
              features={features}
              risk={risk}
              accountsCount={accounts_count}
              spanMinutes={span_minutes}
              titleId={riskTitleId}
            />
          ) : null,
      };
    }
    default:
      return assertNever(group.scheme);
  }
}

export function GroupCard({
  details,
  status,
  children,
}: {
  details: Pick<ReturnType<typeof useGroupDetails>, 'data' | 'isFetching' | 'error' | 'refetch'>;
  status: GroupItem['status'];
  children: ReactNode;
}) {
  const riskTitleId = useId();
  const decisionTitleId = useId();
  const { data: group, isFetching, error, refetch } = details;

  if (error instanceof GroupNotFound) {
    return (
      <Text px="md" size="sm" c="dimmed">
        {error.message}
      </Text>
    );
  }

  const errorNotice = error && (
    <ErrorNotice
      title={error.message}
      wrapText
      onRetry={() => void refetch()}
      retrying={isFetching}
    />
  );
  if (!group && errorNotice) {
    return <Box px="md">{errorNotice}</Box>;
  }
  if (!group) {
    return (
      <Group gap="xs" px="md" role="status">
        <Loader size="sm" />
        <Text size="sm">Загрузка карточки…</Text>
      </Group>
    );
  }

  const { accounts_count, span_minutes, total_amount } = group.features;
  const { clientsCount, summary, riskParts } = getSchemeContent(group, riskTitleId);
  const decision = status !== 'new' && group.decision;

  return (
    <>
      <Stack px="md" pb="sm" gap="md">
        {errorNotice}
        <Group justify="space-between" gap="sm" wrap="nowrap">
          <Text fz={20} fw={700}>
            {schemeLabels[group.scheme]}
          </Text>
          <RiskBadge level={group.risk_level} score={group.risk_score} />
        </Group>
        {summary}
        <div className={classes.facts}>
          <Fact label="счетов" value={accounts_count} />
          {clientsCount !== undefined && <Fact label="клиентов" value={clientsCount} />}
          <Fact label="за" value={`${span_minutes} мин`} />
          <Fact label="оборот" value={formatWholeRub(total_amount)} />
        </div>
        {riskParts && (
          <div>
            <p id={riskTitleId} className={classes.sectionTitle}>
              Из чего риск
            </p>
            {riskParts}
          </div>
        )}
        <section aria-labelledby={decisionTitleId} className={classes.decision}>
          <div className={classes.decisionHead}>
            <p id={decisionTitleId} className={classes.sectionTitle}>
              Решение
            </p>
            <Box aria-live="polite">{status !== 'new' && <StatusBadge status={status} />}</Box>
          </div>
          {decision && (
            <>
              <p className={classes.comment}>{decision.comment}</p>
              <span className={classes.decided}>{formatDecidedAtUtc(decision.decided_at)}</span>
            </>
          )}
          {children}
        </section>
      </Stack>
      <p className={classes.dates}>
        события {formatEventRangeUtc(group.first_event_at, group.last_event_at)}
      </p>
    </>
  );
}
