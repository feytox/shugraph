import { MantineProvider } from '@mantine/core';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { Group } from '@/api/client';
import { GroupCard } from '@/features/group-card/GroupCard';
import { theme } from '@/theme';
import classes from './GroupCard.module.css';

const normalizeSpaces = (text: string | null | undefined) => (text ?? '').replace(/\u00a0/g, ' ');

const farmDetailsWithCollector =
  'Один телефон на несколько клиентов сам по себе не доказывает схему — он бывает у семьи или в офисе. Но несколько клиентов с одного устройства и общий получатель денег — повод проверить версию фермы: возможно, это подставные клиенты, которые дробят суммы и обходят лимиты. Наблюдаемый общий получатель средств усиливает подозрение.';

const farmDetailsWithoutCollector =
  'Один телефон на несколько клиентов сам по себе не доказывает схему — он бывает у семьи или в офисе. Но несколько клиентов с одного устройства — повод проверить версию фермы: возможно, это подставные клиенты, которые дробят суммы и обходят лимиты. Стоит проверить, не управляет ли счетами один человек и не связаны ли владельцы между собой.';

const addressLead =
  'С одного сетевого адреса заходили в личный кабинет разные клиенты с разных устройств.';
const addressDetails =
  'Общий адрес сам по себе не доказывает схему: это может быть публичный Wi-Fi или NAT провайдера. Но близкие по времени входы разных клиентов с одной точки и переводы на общего получателя — повод проверить версию схемы: возможно, за операциями стоит один координатор. Стоит проверить, не совпадают ли устройства и получатели средств у разных клиентов.';

const chainLead = 'Деньги быстро прошли через цепочку посредников.';
const chainDetails =
  'Сама по себе цепочка переводов бывает и у обычного бизнеса — например, у посредников или агентов. Но когда деньги почти без потерь проходят всю цепочку за короткое время, это похоже на транзит: так прогоняют средства через промежуточные счета, чтобы запутать след и затруднить блокировку. Стоит проверить, не связаны ли участники цепочки между собой.';

const ringLead =
  'Деньги перемещались по кругу между счетами участников и вернулись на стартовый счёт.';
const ringDetails =
  'Возврат денег на стартовый счёт бывает и у обычных переводов между своими счетами. Но когда средства ходят по замкнутому кругу между несколькими участниками, это похоже на циклическую схему: так создают видимость оборота в выписке или запутывают след транзакций. Стоит проверить, не связаны ли участники кольца между собой.';

function makeGroup(overrides: Partial<Group>): Group {
  return {
    id: '00000000-0000-4000-8000-000000000001',
    scheme: 'farm',
    status: 'new',
    is_frozen: false,
    risk_level: 'high',
    risk_score: 75,
    risk_parts: {},
    detected_at: '2026-11-05T10:30:00Z',
    first_event_at: '2026-11-05T10:01:00Z',
    last_event_at: '2026-11-05T10:29:00Z',
    features: {
      accounts_count: 4,
      span_minutes: 28,
      total_amount: 16100000,
    },
    members: [],
    logins: [],
    transfers: [],
    ...overrides,
  };
}

function renderCard(group: Group) {
  return render(
    <MantineProvider theme={theme}>
      <GroupCard
        details={{ data: group, isFetching: false, error: null, refetch: vi.fn() }}
        status={group.status}
      >
        <div />
      </GroupCard>
    </MantineProvider>
  );
}

function readFacts(container: HTMLElement) {
  return Array.from(container.querySelectorAll(`.${classes.fact}`)).map((fact) => [
    normalizeSpaces(fact.querySelector('small')?.textContent),
    normalizeSpaces(fact.querySelector('span')?.textContent),
  ]);
}

function readRiskRows() {
  const table = screen.getByRole('table', { name: 'Из чего риск' });
  return within(table)
    .getAllByRole('row')
    .map((row) =>
      within(row)
        .getAllByRole('cell')
        .map((cell) => normalizeSpaces(cell.textContent))
    );
}

type ReferenceCase = {
  name: string;
  group: Partial<Group>;
  title: string;
  riskAriaLabel: string;
  lead: string;
  details: string;
  facts: [string, string][];
  rows: [string, string][];
};

const referenceCases: ReferenceCase[] = [
  {
    name: 'device_farm (farm)',
    group: {
      scheme: 'farm',
      risk_score: 75,
      risk_level: 'high',
      risk_parts: { farm: { scheme: 50, speed: 15, clients: 0, collector: 10 } },
      features: {
        accounts_count: 4,
        span_minutes: 28,
        total_amount: 16100000,
        farm: { clients_count: 3 },
      },
    },
    title: 'Ферма',
    riskAriaLabel: 'Риск высокий: 75',
    lead: 'С одного устройства заходили в личный кабинет разные клиенты (всего 3).',
    details: farmDetailsWithCollector,
    facts: [
      ['счетов', '4'],
      ['клиентов', '3'],
      ['за', '28 мин'],
      ['оборот', '161 000 ₽'],
    ],
    rows: [
      ['Схема «ферма»', '+50'],
      ['Скорость, 28 мин', '+15'],
      ['Клиентов на устройстве, 3', '+0'],
      ['Общий счёт для вывода, есть', '+10'],
    ],
  },
  {
    name: 'farm_and_address (farm)',
    group: {
      scheme: 'farm',
      risk_score: 70,
      risk_level: 'medium',
      risk_parts: { farm: { scheme: 50, speed: 10, clients: 0, collector: 10 } },
      features: {
        accounts_count: 4,
        span_minutes: 35,
        total_amount: 13400000,
        farm: { clients_count: 3 },
      },
    },
    title: 'Ферма',
    riskAriaLabel: 'Риск средний: 70',
    lead: 'С одного устройства заходили в личный кабинет разные клиенты (всего 3).',
    details: farmDetailsWithCollector,
    facts: [
      ['счетов', '4'],
      ['клиентов', '3'],
      ['за', '35 мин'],
      ['оборот', '134 000 ₽'],
    ],
    rows: [
      ['Схема «ферма»', '+50'],
      ['Скорость, 35 мин', '+10'],
      ['Клиентов на устройстве, 3', '+0'],
      ['Общий счёт для вывода, есть', '+10'],
    ],
  },
  {
    name: 'farm_and_chain (farm)',
    group: {
      scheme: 'farm',
      risk_score: 70,
      risk_level: 'medium',
      risk_parts: { farm: { scheme: 50, speed: 10, clients: 0, collector: 10 } },
      features: {
        accounts_count: 4,
        span_minutes: 32,
        total_amount: 12000000,
        farm: { clients_count: 3 },
      },
    },
    title: 'Ферма',
    riskAriaLabel: 'Риск средний: 70',
    lead: 'С одного устройства заходили в личный кабинет разные клиенты (всего 3).',
    details: farmDetailsWithCollector,
    facts: [
      ['счетов', '4'],
      ['клиентов', '3'],
      ['за', '32 мин'],
      ['оборот', '120 000 ₽'],
    ],
    rows: [
      ['Схема «ферма»', '+50'],
      ['Скорость, 32 мин', '+10'],
      ['Клиентов на устройстве, 3', '+0'],
      ['Общий счёт для вывода, есть', '+10'],
    ],
  },
  {
    name: 'shared_address (address)',
    group: {
      scheme: 'address',
      risk_score: 65,
      risk_level: 'medium',
      risk_parts: { address: { scheme: 40, speed: 10, clients: 0, devices: 5, burst: 10 } },
      features: {
        accounts_count: 5,
        span_minutes: 40,
        total_amount: 19500000,
        address: { clients_count: 4, devices_count: 3, burst_minutes: 10 },
      },
    },
    title: 'Адрес',
    riskAriaLabel: 'Риск средний: 65',
    lead: addressLead,
    details: addressDetails,
    facts: [
      ['счетов', '5'],
      ['клиентов', '4'],
      ['за', '40 мин'],
      ['оборот', '195 000 ₽'],
    ],
    rows: [
      ['Схема «адрес»', '+40'],
      ['Скорость, 40 мин', '+10'],
      ['Клиентов на одном адресе, 4', '+0'],
      ['Устройств на одном адресе, 3', '+5'],
      ['Кучность первых входов, 10 мин', '+10'],
    ],
  },
  {
    name: 'farm_and_address (address)',
    group: {
      scheme: 'address',
      risk_score: 60,
      risk_level: 'medium',
      risk_parts: { address: { scheme: 40, speed: 10, clients: 0, devices: 0, burst: 10 } },
      features: {
        accounts_count: 5,
        span_minutes: 40,
        total_amount: 19500000,
        address: { clients_count: 4, devices_count: 2, burst_minutes: 10 },
      },
    },
    title: 'Адрес',
    riskAriaLabel: 'Риск средний: 60',
    lead: addressLead,
    details: addressDetails,
    facts: [
      ['счетов', '5'],
      ['клиентов', '4'],
      ['за', '40 мин'],
      ['оборот', '195 000 ₽'],
    ],
    rows: [
      ['Схема «адрес»', '+40'],
      ['Скорость, 40 мин', '+10'],
      ['Клиентов на одном адресе, 4', '+0'],
      ['Устройств на одном адресе, 2', '+0'],
      ['Кучность первых входов, 10 мин', '+10'],
    ],
  },
  {
    name: 'address_and_ring (address)',
    group: {
      scheme: 'address',
      risk_score: 65,
      risk_level: 'medium',
      risk_parts: { address: { scheme: 40, speed: 10, clients: 0, devices: 5, burst: 10 } },
      features: {
        accounts_count: 5,
        span_minutes: 40,
        total_amount: 19500000,
        address: { clients_count: 4, devices_count: 3, burst_minutes: 10 },
      },
    },
    title: 'Адрес',
    riskAriaLabel: 'Риск средний: 65',
    lead: addressLead,
    details: addressDetails,
    facts: [
      ['счетов', '5'],
      ['клиентов', '4'],
      ['за', '40 мин'],
      ['оборот', '195 000 ₽'],
    ],
    rows: [
      ['Схема «адрес»', '+40'],
      ['Скорость, 40 мин', '+10'],
      ['Клиентов на одном адресе, 4', '+0'],
      ['Устройств на одном адресе, 3', '+5'],
      ['Кучность первых входов, 10 мин', '+10'],
    ],
  },
  {
    name: 'fast_chain (chain)',
    group: {
      scheme: 'chain',
      risk_score: 85,
      risk_level: 'high',
      risk_parts: { chain: { scheme: 55, speed: 15, hops: 10, preserved: 5 } },
      features: {
        accounts_count: 5,
        span_minutes: 11,
        total_amount: 32450000,
        chain: { hops_count: 4, preserved_percent: 94 },
      },
    },
    title: 'Цепочка',
    riskAriaLabel: 'Риск высокий: 85',
    lead: chainLead,
    details: chainDetails,
    facts: [
      ['счетов', '5'],
      ['за', '11 мин'],
      ['оборот', '324 500 ₽'],
    ],
    rows: [
      ['Схема «цепочка»', '+55'],
      ['Скорость, 11 мин', '+15'],
      ['Переводов в цепочке, 4', '+10'],
      ['Дошло до конца цепочки, 94%', '+5'],
    ],
  },
  {
    name: 'farm_and_chain (chain)',
    group: {
      scheme: 'chain',
      risk_score: 75,
      risk_level: 'high',
      risk_parts: { chain: { scheme: 55, speed: 15, hops: 0, preserved: 5 } },
      features: {
        accounts_count: 4,
        span_minutes: 14,
        total_amount: 5850000,
        chain: { hops_count: 3, preserved_percent: 95 },
      },
    },
    title: 'Цепочка',
    riskAriaLabel: 'Риск высокий: 75',
    lead: chainLead,
    details: chainDetails,
    facts: [
      ['счетов', '4'],
      ['за', '14 мин'],
      ['оборот', '58 500 ₽'],
    ],
    rows: [
      ['Схема «цепочка»', '+55'],
      ['Скорость, 14 мин', '+15'],
      ['Переводов в цепочке, 3', '+0'],
      ['Дошло до конца цепочки, 95%', '+5'],
    ],
  },
  {
    name: 'chain_and_ring (chain)',
    group: {
      scheme: 'chain',
      risk_score: 80,
      risk_level: 'high',
      risk_parts: { chain: { scheme: 55, speed: 15, hops: 0, preserved: 10 } },
      features: {
        accounts_count: 4,
        span_minutes: 14,
        total_amount: 26450000,
        chain: { hops_count: 3, preserved_percent: 96 },
      },
    },
    title: 'Цепочка',
    riskAriaLabel: 'Риск высокий: 80',
    lead: chainLead,
    details: chainDetails,
    facts: [
      ['счетов', '4'],
      ['за', '14 мин'],
      ['оборот', '264 500 ₽'],
    ],
    rows: [
      ['Схема «цепочка»', '+55'],
      ['Скорость, 14 мин', '+15'],
      ['Переводов в цепочке, 3', '+0'],
      ['Дошло до конца цепочки, 96%', '+10'],
    ],
  },
  {
    name: 'ring (ring)',
    group: {
      scheme: 'ring',
      risk_score: 85,
      risk_level: 'high',
      risk_parts: { ring: { scheme: 65, speed: 10, rounds: 0, accounts: 0, preserved: 10 } },
      features: {
        accounts_count: 3,
        span_minutes: 57,
        total_amount: 59000000,
        ring: { rounds_count: 2, preserved_percent: 97 },
      },
    },
    title: 'Кольцо',
    riskAriaLabel: 'Риск высокий: 85',
    lead: ringLead,
    details: ringDetails,
    facts: [
      ['счетов', '3'],
      ['за', '57 мин'],
      ['оборот', '590 000 ₽'],
    ],
    rows: [
      ['Схема «кольцо»', '+65'],
      ['Скорость, 57 мин', '+10'],
      ['Кругов в кольце, 2', '+0'],
      ['Счетов в кольце, 3', '+0'],
      ['Вернулось на стартовый счёт, 97%', '+10'],
    ],
  },
  {
    name: 'address_and_ring (ring)',
    group: {
      scheme: 'ring',
      risk_score: 85,
      risk_level: 'high',
      risk_parts: { ring: { scheme: 65, speed: 10, rounds: 0, accounts: 0, preserved: 10 } },
      features: {
        accounts_count: 3,
        span_minutes: 56,
        total_amount: 59000000,
        ring: { rounds_count: 2, preserved_percent: 97 },
      },
    },
    title: 'Кольцо',
    riskAriaLabel: 'Риск высокий: 85',
    lead: ringLead,
    details: ringDetails,
    facts: [
      ['счетов', '3'],
      ['за', '56 мин'],
      ['оборот', '590 000 ₽'],
    ],
    rows: [
      ['Схема «кольцо»', '+65'],
      ['Скорость, 56 мин', '+10'],
      ['Кругов в кольце, 2', '+0'],
      ['Счетов в кольце, 3', '+0'],
      ['Вернулось на стартовый счёт, 97%', '+10'],
    ],
  },
  {
    name: 'chain_and_ring (ring)',
    group: {
      scheme: 'ring',
      risk_score: 85,
      risk_level: 'high',
      risk_parts: { ring: { scheme: 65, speed: 10, rounds: 0, accounts: 0, preserved: 10 } },
      features: {
        accounts_count: 3,
        span_minutes: 58,
        total_amount: 41260000,
        ring: { rounds_count: 2, preserved_percent: 96 },
      },
    },
    title: 'Кольцо',
    riskAriaLabel: 'Риск высокий: 85',
    lead: ringLead,
    details: ringDetails,
    facts: [
      ['счетов', '3'],
      ['за', '58 мин'],
      ['оборот', '412 600 ₽'],
    ],
    rows: [
      ['Схема «кольцо»', '+65'],
      ['Скорость, 58 мин', '+10'],
      ['Кругов в кольце, 2', '+0'],
      ['Счетов в кольце, 3', '+0'],
      ['Вернулось на стартовый счёт, 96%', '+10'],
    ],
  },
];

describe('GroupCard: шаблоны карточек из docs/cards', () => {
  it.each(referenceCases)(
    'эталонный сценарий $name',
    ({ group, title, riskAriaLabel, lead, details, facts, rows }) => {
      const { container } = renderCard(makeGroup(group));

      expect(screen.getByText(title)).toBeVisible();
      expect(screen.getByLabelText(riskAriaLabel)).toBeVisible();

      const leadNode = screen.getByText(lead);
      const detailsNode = screen.getByText(details);
      const summary = leadNode.closest('summary');
      const disclosure = summary?.closest('details');
      expect(summary).not.toBeNull();
      expect(disclosure).not.toHaveAttribute('open');
      expect(leadNode).toBeVisible();
      expect(detailsNode).not.toBeVisible();

      fireEvent.click(summary!);
      expect(disclosure).toHaveAttribute('open');
      expect(detailsNode).toBeVisible();

      expect(readFacts(container)).toEqual(facts);
      expect(readRiskRows()).toEqual(rows);

      const tableRows = within(screen.getByRole('table', { name: 'Из чего риск' })).getAllByRole(
        'row'
      );
      rows.forEach(([, points], index) => {
        if (points === '+0') {
          expect(tableRows[index]).toHaveClass(classes.zero);
        } else {
          expect(tableRows[index]).not.toHaveClass(classes.zero);
        }
      });
    }
  );

  it('ферма без сборщика (collector === 0) берёт число клиентов из features.farm.clients_count, а не из logins', () => {
    const { container } = renderCard(
      makeGroup({
        scheme: 'farm',
        risk_score: 65,
        risk_level: 'medium',
        risk_parts: { farm: { scheme: 50, speed: 15, clients: 0, collector: 0 } },
        features: {
          accounts_count: 4,
          span_minutes: 20,
          total_amount: 9000000,
          farm: { clients_count: 5 },
        },
        logins: [
          {
            event_id: 'evt-only-one',
            occurred_at: '2026-11-05T10:01:00Z',
            account_id: 'acc-1',
            client_id: 'cli-1',
            device_id: 'dev-1',
            address_id: '198.51.100.1',
          },
        ],
      })
    );

    const lead = screen.getByText(
      'С одного устройства заходили в личный кабинет разные клиенты (всего 5).'
    );
    fireEvent.click(lead.closest('summary')!);
    expect(screen.getByText(farmDetailsWithoutCollector)).toBeVisible();
    expect(readFacts(container)).toEqual([
      ['счетов', '4'],
      ['клиентов', '5'],
      ['за', '20 мин'],
      ['оборот', '90 000 ₽'],
    ]);
    expect(readRiskRows()).toEqual([
      ['Схема «ферма»', '+50'],
      ['Скорость, 20 мин', '+15'],
      ['Клиентов на устройстве, 5', '+0'],
      ['Общий счёт для вывода, нет', '+0'],
    ]);
  });

  it('адрес берёт число клиентов из features.address.clients_count, даже если logins пуст', () => {
    const { container } = renderCard(
      makeGroup({
        scheme: 'address',
        risk_score: 65,
        risk_level: 'medium',
        risk_parts: { address: { scheme: 40, speed: 10, clients: 0, devices: 5, burst: 10 } },
        features: {
          accounts_count: 5,
          span_minutes: 40,
          total_amount: 19500000,
          address: { clients_count: 4, devices_count: 3, burst_minutes: 10 },
        },
        logins: [],
      })
    );

    expect(readFacts(container)).toEqual([
      ['счетов', '5'],
      ['клиентов', '4'],
      ['за', '40 мин'],
      ['оборот', '195 000 ₽'],
    ]);
  });

  it.each(['chain', 'ring'] as const)(
    'плашка «клиентов» никогда не показывается для схемы %s',
    (scheme) => {
      const { container } = renderCard(
        makeGroup({
          scheme,
          risk_parts:
            scheme === 'chain'
              ? { chain: { scheme: 55, speed: 15, hops: 10, preserved: 5 } }
              : { ring: { scheme: 65, speed: 10, rounds: 0, accounts: 0, preserved: 10 } },
          features: {
            accounts_count: 4,
            span_minutes: 15,
            total_amount: 10000000,
            farm: { clients_count: 3 },
            address: { clients_count: 4, devices_count: 3, burst_minutes: 10 },
            ...(scheme === 'chain'
              ? { chain: { hops_count: 3, preserved_percent: 95 } }
              : { ring: { rounds_count: 2, preserved_percent: 97 } }),
          },
        })
      );

      expect(readFacts(container).map(([label]) => label)).toEqual(['счетов', 'за', 'оборот']);
    }
  );

  it.each([
    {
      name: 'farm без features.farm',
      group: {
        scheme: 'farm' as const,
        risk_parts: { farm: { scheme: 50, speed: 15, clients: 0, collector: 10 } },
        features: { accounts_count: 4, span_minutes: 28, total_amount: 16100000 },
      },
      expectedFactLabels: ['счетов', 'за', 'оборот'],
    },
    {
      name: 'farm без risk_parts.farm',
      group: {
        scheme: 'farm' as const,
        risk_parts: {},
        features: {
          accounts_count: 4,
          span_minutes: 28,
          total_amount: 16100000,
          farm: { clients_count: 3 },
        },
      },
      expectedFactLabels: ['счетов', 'клиентов', 'за', 'оборот'],
    },
    {
      name: 'address без features.address',
      group: {
        scheme: 'address' as const,
        risk_parts: { address: { scheme: 40, speed: 10, clients: 0, devices: 5, burst: 10 } },
        features: { accounts_count: 5, span_minutes: 40, total_amount: 19500000 },
      },
      expectedFactLabels: ['счетов', 'за', 'оборот'],
    },
    {
      name: 'address без risk_parts.address',
      group: {
        scheme: 'address' as const,
        risk_parts: {},
        features: {
          accounts_count: 5,
          span_minutes: 40,
          total_amount: 19500000,
          address: { clients_count: 4, devices_count: 3, burst_minutes: 10 },
        },
      },
      expectedFactLabels: ['счетов', 'клиентов', 'за', 'оборот'],
    },
    {
      name: 'chain без features.chain',
      group: {
        scheme: 'chain' as const,
        risk_parts: { chain: { scheme: 55, speed: 15, hops: 10, preserved: 5 } },
        features: { accounts_count: 5, span_minutes: 11, total_amount: 32450000 },
      },
      expectedFactLabels: ['счетов', 'за', 'оборот'],
    },
    {
      name: 'chain без risk_parts.chain',
      group: {
        scheme: 'chain' as const,
        risk_parts: {},
        features: {
          accounts_count: 5,
          span_minutes: 11,
          total_amount: 32450000,
          chain: { hops_count: 4, preserved_percent: 94 },
        },
      },
      expectedFactLabels: ['счетов', 'за', 'оборот'],
    },
    {
      name: 'ring без features.ring',
      group: {
        scheme: 'ring' as const,
        risk_parts: { ring: { scheme: 65, speed: 10, rounds: 0, accounts: 0, preserved: 10 } },
        features: { accounts_count: 3, span_minutes: 57, total_amount: 59000000 },
      },
      expectedFactLabels: ['счетов', 'за', 'оборот'],
    },
    {
      name: 'ring без risk_parts.ring',
      group: {
        scheme: 'ring' as const,
        risk_parts: {},
        features: {
          accounts_count: 3,
          span_minutes: 57,
          total_amount: 59000000,
          ring: { rounds_count: 2, preserved_percent: 97 },
        },
      },
      expectedFactLabels: ['счетов', 'за', 'оборот'],
    },
  ])(
    'аккуратно скрывает объяснение и таблицу, если нет пары features/risk_parts: $name',
    ({ group, expectedFactLabels }) => {
      const { container } = renderCard(makeGroup(group));

      expect(container.querySelector('details')).toBeNull();
      expect(screen.queryByRole('table', { name: 'Из чего риск' })).not.toBeInTheDocument();
      expect(readFacts(container).map(([label]) => label)).toEqual(expectedFactLabels);
    }
  );

  it('отменяет выделение текста при повторных кликах по раскрытию, но не мешает одиночному', () => {
    const { container } = renderCard(
      makeGroup({
        scheme: 'farm',
        risk_parts: { farm: { scheme: 50, speed: 15, clients: 0, collector: 10 } },
        features: {
          accounts_count: 4,
          span_minutes: 28,
          total_amount: 16100000,
          farm: { clients_count: 3 },
        },
      })
    );
    const summary = container.querySelector('summary');
    expect(summary).not.toBeNull();
    if (!summary) throw new Error('Нет summary');

    const singleClick = new MouseEvent('mousedown', { bubbles: true, cancelable: true, detail: 1 });
    fireEvent(summary, singleClick);
    expect(singleClick.defaultPrevented).toBe(false);

    const doubleClick = new MouseEvent('mousedown', { bubbles: true, cancelable: true, detail: 2 });
    fireEvent(summary, doubleClick);
    expect(doubleClick.defaultPrevented).toBe(true);
  });
});
