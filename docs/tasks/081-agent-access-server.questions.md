# Task 081 — AC-6 faucet Column conflict

AC-6 says that `search_tasks` for «кран» finds «Починить кран на кухне» in «Дом» · «Сделать». `docs/spec/seed.md` places that Task in «В работе», and its other derived values depend on that dataset.

Options:
- Follow AC-6 and expect «Сделать».
- Follow seed.md and expect «В работе».

Recommendation: seed.md wins; correct AC-6 to «В работе». Part B tests must not encode «Сделать» unless the Owner answers otherwise. This question does not block Part A, which does not exercise Task search.
