/** api-planned.md block M/4: an Agent token without its secret. */
export interface AgentToken {
  id: number;
  name: string;
  createdAt: number;
  lastUsedAt: number | null;
}

/** api-planned.md block M/4: the one answer that returns the secret. */
export interface AgentTokenCreated {
  token: AgentToken;
  value: string;
}

/** The address of brief 9.23 and the Settings recording of frame 80. */
export const designPublicUrl = 'http://192.168.1.10:8080';

/** The design-only token value of brief 9.23; it is never a working secret. */
export const designAgentTokenValue = 'mj_MOCKtokenMOCKtokenMOCKtokenMOCKtokenMOCKtok';

/** The two seed.md "Agent tokens" rows, in creation order. Ids are mockup-only. */
export const designAgentTokens: AgentToken[] = [
  {
    id: 1,
    name: 'Claude Code',
    createdAt: Date.parse('2026-10-04T11:00:00+03:00'),
    lastUsedAt: Date.parse('2026-10-14T10:42:00+03:00'),
  },
  {
    id: 2,
    name: 'Codex',
    createdAt: Date.parse('2026-10-12T11:00:00+03:00'),
    lastUsedAt: null,
  },
];

/** The deterministic created value of design-only frame 87 (brief 9.23). */
export const designCreatedAgentToken: AgentTokenCreated = {
  token: {
    id: 3,
    name: 'Cursor',
    createdAt: Date.parse('2026-10-14T11:00:00+03:00'),
    lastUsedAt: null,
  },
  value: designAgentTokenValue,
};
