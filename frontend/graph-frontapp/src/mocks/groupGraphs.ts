import type { GraphNode, Group, GroupGraph, GroupItem } from '@/api/client';

type Login = { event: string; at: string; account: string; device: string; address: string };
type Transfer = { event: string; at: string; from: string; to: string; rub: number };
type Events = { owners: Record<string, string>; logins: Login[]; transfers: Transfer[] };

export type MockGroup = {
  item: GroupItem;
  graph: GroupGraph;
  evidence: Pick<Group, 'members' | 'logins' | 'transfers'>;
};

export function mockGroup({ item, events }: { item: GroupItem; events: Events }): MockGroup {
  const { owners, logins, transfers } = events;
  return {
    item,
    graph: buildGraph(item.id, events),
    evidence: {
      members: Object.entries(owners).map(([id, client_id]) => ({ id, client_id })),
      logins: logins.map((login) => ({
        event_id: login.event,
        occurred_at: login.at,
        account_id: login.account,
        client_id: owners[login.account],
        device_id: login.device,
        address_id: login.address,
      })),
      transfers: transfers.map((transfer) => ({
        event_id: transfer.event,
        occurred_at: transfer.at,
        from_account_id: transfer.from,
        from_client_id: owners[transfer.from],
        to_account_id: transfer.to,
        to_client_id: owners[transfer.to],
        amount: Math.round(transfer.rub * 100),
      })),
    },
  };
}

const node = (type: GraphNode['type'], entityId: string): GraphNode => ({
  id: `${type}:${entityId}`,
  type,
  entity_id: entityId,
});

const unique = (values: string[]) => [...new Set(values)];

function buildGraph(groupId: string, { owners, logins, transfers }: Events): GroupGraph {
  const accounts = Object.keys(owners);
  return {
    group_id: groupId,
    nodes: [
      ...unique(Object.values(owners)).map((client) => node('client', client)),
      ...accounts.map((account) => node('account', account)),
      ...unique(logins.map((login) => login.device)).map((device) => node('device', device)),
      ...unique(logins.map((login) => login.address)).map((address) =>
        node('network_address', address)
      ),
    ],
    ownerships: accounts.map((account) => ({
      id: `ownership:${account}`,
      source: `client:${owners[account]}`,
      target: `account:${account}`,
    })),
    logins: logins.flatMap((login) => [
      {
        id: `login:${login.event}:device`,
        event_id: login.event,
        occurred_at: login.at,
        source: `account:${login.account}`,
        target: `device:${login.device}`,
      },
      {
        id: `login:${login.event}:address`,
        event_id: login.event,
        occurred_at: login.at,
        source: `account:${login.account}`,
        target: `network_address:${login.address}`,
      },
    ]),
    transfers: transfers.map((transfer) => ({
      id: `transfer:${transfer.event}`,
      event_id: transfer.event,
      occurred_at: transfer.at,
      source: `account:${transfer.from}`,
      target: `account:${transfer.to}`,
      amount: Math.round(transfer.rub * 100),
    })),
  };
}

const farmAt = (time: string) => `2026-11-12T${time}:00Z`;
const farmId = '6f1c2a3e-1b7d-4c1a-9e51-0a1b2c3d4e03';
const farm = mockGroup({
  item: {
    id: farmId,
    scheme: 'farm',
    status: 'new',
    risk_level: 'high',
    risk_score: 75,
    risk_parts: { farm: { scheme: 50, speed: 15, clients: 0, collector: 10 } },
    detected_at: farmAt('10:30'),
    first_event_at: farmAt('10:01'),
    last_event_at: farmAt('10:29'),
    features: {
      accounts_count: 4,
      span_minutes: 28,
      total_amount: 16100000,
      farm: { clients_count: 3 },
    },
  },
  events: {
    owners: {
      'acc-ravil': 'cli-ravil',
      'acc-sasha': 'cli-sasha',
      'acc-dima': 'cli-dima',
      'acc-collector': 'cli-organizer',
    },
    logins: [
      {
        event: 'evt-df-with-0001',
        at: farmAt('10:01'),
        account: 'acc-ravil',
        device: 'dev-common',
        address: '198.51.100.21',
      },
      {
        event: 'evt-df-with-0002',
        at: farmAt('10:09'),
        account: 'acc-sasha',
        device: 'dev-common',
        address: '198.51.100.22',
      },
      {
        event: 'evt-df-with-0003',
        at: farmAt('10:16'),
        account: 'acc-dima',
        device: 'dev-common',
        address: '198.51.100.23',
      },
    ],
    transfers: [
      {
        event: 'evt-df-with-0004',
        at: farmAt('10:20'),
        from: 'acc-ravil',
        to: 'acc-collector',
        rub: 52000,
      },
      {
        event: 'evt-df-with-0005',
        at: farmAt('10:24'),
        from: 'acc-sasha',
        to: 'acc-collector',
        rub: 42000,
      },
      {
        event: 'evt-df-with-0006',
        at: farmAt('10:29'),
        from: 'acc-dima',
        to: 'acc-collector',
        rub: 67000,
      },
    ],
  },
});

const addressAt = (time: string) => `2026-11-19T${time}:00Z`;
const addressId = '6f1c2a3e-1b7d-4c1a-9e51-0a1b2c3d4e04';
const address = mockGroup({
  item: {
    id: addressId,
    scheme: 'address',
    status: 'new',
    risk_level: 'medium',
    risk_score: 65,
    risk_parts: { address: { scheme: 40, speed: 10, clients: 0, devices: 5, burst: 10 } },
    detected_at: addressAt('18:41'),
    first_event_at: addressAt('18:00'),
    last_event_at: addressAt('18:40'),
    features: {
      accounts_count: 5,
      span_minutes: 40,
      total_amount: 19500000,
      address: { clients_count: 4, devices_count: 3, burst_minutes: 10 },
    },
  },
  events: {
    owners: {
      'acc-anna': 'cli-anna',
      'acc-boris': 'cli-boris',
      'acc-vera': 'cli-vera',
      'acc-vova': 'cli-vova',
      'acc-collector': 'cli-organizer',
    },
    logins: [
      {
        event: 'evt-sa-with-0001',
        at: addressAt('18:00'),
        account: 'acc-anna',
        device: 'dev-anna',
        address: '198.51.100.61',
      },
      {
        event: 'evt-sa-with-0002',
        at: addressAt('18:04'),
        account: 'acc-boris',
        device: 'dev-boris',
        address: '198.51.100.61',
      },
      {
        event: 'evt-sa-with-0003',
        at: addressAt('18:07'),
        account: 'acc-vera',
        device: 'dev-vera',
        address: '198.51.100.61',
      },
      {
        event: 'evt-sa-with-0004',
        at: addressAt('18:10'),
        account: 'acc-vova',
        device: 'dev-vera',
        address: '198.51.100.61',
      },
    ],
    transfers: [
      {
        event: 'evt-sa-with-0005',
        at: addressAt('18:25'),
        from: 'acc-anna',
        to: 'acc-collector',
        rub: 52000,
      },
      {
        event: 'evt-sa-with-0006',
        at: addressAt('18:30'),
        from: 'acc-boris',
        to: 'acc-collector',
        rub: 43000,
      },
      {
        event: 'evt-sa-with-0007',
        at: addressAt('18:35'),
        from: 'acc-vera',
        to: 'acc-collector',
        rub: 39000,
      },
      {
        event: 'evt-sa-with-0008',
        at: addressAt('18:40'),
        from: 'acc-vova',
        to: 'acc-collector',
        rub: 61000,
      },
    ],
  },
});

const chainAt = (time: string) => `2026-11-11T${time}:00Z`;
const chainId = '6f1c2a3e-1b7d-4c1a-9e51-0a1b2c3d4e02';
const chain = mockGroup({
  item: {
    id: chainId,
    scheme: 'chain',
    status: 'new',
    risk_level: 'high',
    risk_score: 85,
    risk_parts: { chain: { scheme: 55, speed: 15, hops: 10, preserved: 5 } },
    detected_at: chainAt('18:15'),
    first_event_at: chainAt('18:03'),
    last_event_at: chainAt('18:14'),
    features: {
      accounts_count: 5,
      span_minutes: 11,
      total_amount: 32450000,
      chain: { hops_count: 4, preserved_percent: 94 },
    },
  },
  events: {
    owners: {
      'acc-oleg': 'cli-oleg',
      'acc-igor': 'cli-igor',
      'acc-pavel': 'cli-pavel',
      'acc-roman': 'cli-roman',
      'acc-timur': 'cli-timur',
    },
    logins: [],
    transfers: [
      {
        event: 'evt-fc-with-0001',
        at: chainAt('18:03'),
        from: 'acc-oleg',
        to: 'acc-igor',
        rub: 83500,
      },
      {
        event: 'evt-fc-with-0002',
        at: chainAt('18:07'),
        from: 'acc-igor',
        to: 'acc-pavel',
        rub: 82000,
      },
      {
        event: 'evt-fc-with-0003',
        at: chainAt('18:11'),
        from: 'acc-pavel',
        to: 'acc-roman',
        rub: 80000,
      },
      {
        event: 'evt-fc-with-0004',
        at: chainAt('18:14'),
        from: 'acc-roman',
        to: 'acc-timur',
        rub: 79000,
      },
    ],
  },
});

const ringAt = (time: string) => `2026-11-17T${time}:00Z`;
const ringId = '6f1c2a3e-1b7d-4c1a-9e51-0a1b2c3d4e01';
const ring = mockGroup({
  item: {
    id: ringId,
    scheme: 'ring',
    status: 'new',
    risk_level: 'high',
    risk_score: 85,
    risk_parts: { ring: { scheme: 65, speed: 10, rounds: 0, accounts: 0, preserved: 10 } },
    detected_at: ringAt('20:58'),
    first_event_at: ringAt('20:00'),
    last_event_at: ringAt('20:57'),
    features: {
      accounts_count: 3,
      span_minutes: 57,
      total_amount: 59000000,
      ring: { rounds_count: 2, preserved_percent: 97 },
    },
  },
  events: {
    owners: {
      'acc-artem': 'cli-artem',
      'acc-bogdan': 'cli-bogdan',
      'acc-vlad': 'cli-vlad',
    },
    logins: [],
    transfers: [
      {
        event: 'evt-ring-with-0001',
        at: ringAt('20:00'),
        from: 'acc-artem',
        to: 'acc-bogdan',
        rub: 100000,
      },
      {
        event: 'evt-ring-with-0002',
        at: ringAt('20:09'),
        from: 'acc-bogdan',
        to: 'acc-vlad',
        rub: 98000,
      },
      {
        event: 'evt-ring-with-0003',
        at: ringAt('20:17'),
        from: 'acc-vlad',
        to: 'acc-artem',
        rub: 97000,
      },
      {
        event: 'evt-ring-with-0004',
        at: ringAt('20:40'),
        from: 'acc-artem',
        to: 'acc-bogdan',
        rub: 100000,
      },
      {
        event: 'evt-ring-with-0005',
        at: ringAt('20:49'),
        from: 'acc-bogdan',
        to: 'acc-vlad',
        rub: 98000,
      },
      {
        event: 'evt-ring-with-0006',
        at: ringAt('20:57'),
        from: 'acc-vlad',
        to: 'acc-artem',
        rub: 97000,
      },
    ],
  },
});

export const mockGroups: MockGroup[] = [farm, address, chain, ring];
