import { notifications, type NotificationData } from '@mantine/notifications';

export function createReplacingNotifier() {
  let shownId: string | undefined;

  return (notification: Omit<NotificationData, 'id'>) => {
    if (shownId !== undefined) {
      notifications.hide(shownId);
    }
    // A new id restarts the auto-close timer. Mantine keeps the old timer when the id is reused.
    shownId = notifications.show(notification);
  };
}
