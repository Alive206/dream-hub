# Frontend (Web first, Mini Program ready)

## Target
- First release runs on Web.
- Keep architecture portable to Mini Program in next phase.

## Current stack
- `React + Vite + TypeScript`
- Route layer: `react-router-dom`
- API client layer: `src/api/client.ts`

## Migration strategy for Mini Program
- Keep page-level business logic in reusable hooks/services.
- Move UI components to platform adapters gradually.
- If moving to Taro, keep API/client/domain contracts unchanged.

## Implemented pages
- Dream submit page
- Dream result page
- Dream history page
- Dream detail page

## Validation commands
- `npm test`
- `npm run lint`
- `npm run build`
- `npm run visual-check`

## Shared API contract
Use backend routes defined in `../Prompt.md`:
- `POST /api/v1/dreams`
- `GET /api/v1/dreams/{dreamId}`
- `GET /api/v1/dreams/{dreamId}/status`
- `GET /api/v1/dreams`
- `DELETE /api/v1/dreams/{dreamId}`
- `POST /api/v1/dreams/{dreamId}/retry`
