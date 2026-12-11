import { describe, expect, it } from 'vitest';
import { apiClient } from '@/api/client';
import { mockGroups } from '@/mocks/groupGraphs';
import { createGroupsDemo } from '@/mocks/groupsDemo';

describe('моки решений по группам', () => {
  const targetId = mockGroups[0].item.id;

  it('saveSolution и getGroup отдают одного автора решения', () => {
    const demo = createGroupsDemo();
    const item = demo.getItem(targetId);
    if (!item) throw new Error('Нет тестовой группы');

    const saved = demo.saveSolution(item, {
      status: 'approved',
      decision_comment: 'Подтверждено',
    });
    const card = demo.getGroup(targetId);

    expect(saved.decision.decided_by_login.trim().length).toBeGreaterThan(0);
    expect(saved.decision.decided_by_name.trim().length).toBeGreaterThan(0);
    expect(card?.decision).toEqual(saved.decision);
  });

  it('HTTP-ручки сохранения решения и чтения карточки отдают одного автора', async () => {
    const patch = await apiClient.PATCH('/api/v1/groups/{group_id}/solution', {
      params: { path: { group_id: targetId } },
      body: { status: 'declined', decision_comment: 'Ложное срабатывание' },
    });
    expect(patch.response.status).toBe(200);
    expect(patch.data?.decision.decided_by_login.trim().length).toBeGreaterThan(0);
    expect(patch.data?.decision.decided_by_name.trim().length).toBeGreaterThan(0);

    const card = await apiClient.GET('/api/v1/groups/{group_id}', {
      params: { path: { group_id: targetId } },
    });
    expect(card.response.status).toBe(200);
    expect(card.data?.is_frozen).toBe(true);
    expect(card.data?.status).toBe('declined');
    expect(card.data?.decision).toEqual(patch.data?.decision);
  });
});
