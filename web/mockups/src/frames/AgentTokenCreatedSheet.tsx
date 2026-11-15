import { useState } from 'react';
import { designCreatedAgentToken, designPublicUrl } from '../../planned/data/agentTokens';
import {
  AgentTokenCreatedDialog,
  SettingsPage,
} from '../../planned/src/features/settings/SettingsPage';

/**
 * Design-only frame 87 (brief 9.23): the created dialog with its fixed token
 * value over the planned Settings page. The product value is random, so no
 * play step or API answer can produce this deterministic frame.
 */
export default function AgentTokenCreatedSheet() {
  const [opened, setOpened] = useState(true);

  return (
    <>
      <SettingsPage />
      <AgentTokenCreatedDialog
        opened={opened}
        onClose={() => setOpened(false)}
        address={designPublicUrl}
        value={designCreatedAgentToken.value}
      />
    </>
  );
}
