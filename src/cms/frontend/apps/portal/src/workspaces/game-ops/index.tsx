// Workspace game_ops (A. Game Operations Console) — lazy chunk (F050-AC-02, F051-AC-10, F079-AC-18). Menus, paths and
// permissions come from the generated catalog (ADR-0090); this file only attaches a screen to each menu key. The chunk
// is never a security layer: module game authorizes every request (AGENTS R20). Menus of other features keep the
// placeholder: players and parties (F080). Thi đấu (F108) reuses the console screens with the competition config types of
// module competition; Vi phạm thi đấu (F142) the integrity review and match voids of module
// competition; chat assets (sticker packs, GIF library) and translations: F082.
import { lazy, Suspense } from 'react';
import { Loading, placeholderScreen, WorkspaceRoutes, type MenuScreens } from '../../permissions/RequirePermission';
import { configMenuScreen } from './ConfigMenuScreen';
import { GameDashboard } from './dashboard/GameDashboard';
import { GameMediaPage } from './media/GameMediaPage';
import { ReviewQueuePage } from './review/ReviewQueuePage';
import { TranslationsPage } from './translations/TranslationsPage';

// F142-AC-28: "Vi phạm thi đấu" is a lazy chunk of its own — MenuGate shows the 403 page before it is ever loaded.
const LazyIntegrityPage = lazy(() => import('./integrity/IntegrityPage').then((m) => ({ default: m.IntegrityPage })));

function IntegrityScreen({ title, description }: { title: string; description?: string }) {
  return (
    <Suspense fallback={<Loading />}>
      <LazyIntegrityPage title={title} description={description} />
    </Suspense>
  );
}

export const screens = {
  'menu.game_ops.dashboard': GameDashboard,
  'menu.game_ops.world': configMenuScreen('world'),
  'menu.game_ops.npcs': configMenuScreen('npcs'),
  'menu.game_ops.quests': configMenuScreen('quests'),
  'menu.game_ops.minigames': configMenuScreen('minigames'),
  'menu.game_ops.challenges': configMenuScreen('challenges'),
  'menu.game_ops.bosses': configMenuScreen('bosses'),
  'menu.game_ops.progression': configMenuScreen('progression'),
  'menu.game_ops.achievements': configMenuScreen('achievements'),
  'menu.game_ops.items': configMenuScreen('items'),
  'menu.game_ops.shop': configMenuScreen('shop'),
  'menu.game_ops.rewards': configMenuScreen('rewards'),
  'menu.game_ops.events': configMenuScreen('events'),
  'menu.game_ops.competition': configMenuScreen('competition'), // F108 US2 (module competition)
  'menu.game_ops.integrity': IntegrityScreen, // F142 (module competition: review queue, four-eyes voids)
  'menu.game_ops.chat_assets': configMenuScreen('chat_assets'),
  'menu.game_ops.media': GameMediaPage,
  'menu.game_ops.translations': TranslationsPage,
  'menu.game_ops.players': placeholderScreen,
  'menu.game_ops.parties': placeholderScreen,
  'menu.game_ops.review': ReviewQueuePage,
} satisfies MenuScreens<'game_ops'>;

export default function GameOpsWorkspace() {
  return <WorkspaceRoutes workspace="game_ops" screens={screens} />;
}
