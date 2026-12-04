# WillChat Web

使用 React、Vite 8 與 TypeScript 6。需要 Node.js 20.19+ 或 22.12+，建議使用受支援的 LTS 版本。在儲存庫根目錄執行：

```sh
npm --prefix apps/web ci
npm --prefix apps/web start
```

`npm run dev` 也可啟動開發伺服器。開啟 `http://localhost:3000`；連接埠被占用時會直接報錯。

## 後端連線

請先啟動 Go 後端。開發伺服器將 `/auth`、`/api`、`/health` 與 `/ws` 轉發到 `http://127.0.0.1:8080`，保留路徑與查詢參數。熱更新使用獨立的 `/vite-hmr`，不占用聊天的 `/ws`。可在 `vite.config.ts` 調整代理目標。

預設使用同來源 API。若需使用其他來源，在 `.env.local` 設定 `VITE_API_URL=https://chat.example.com` 後重新啟動／建置。WebSocket 也會使用此網址，並自動轉成 `ws:` 或 `wss:`。原 CRA 的 `REACT_APP_API_URL` 已移除。不要在 `VITE_` 變數放密鑰，這些值會公開在前端程式中。

## 驗證與部署

```sh
npm --prefix apps/web run typecheck
npm --prefix apps/web test
npm --prefix apps/web run build
npm --prefix apps/web run preview
```

測試驗證 Vite 入口、HTTP 與 WebSocket 代理，不連線真實資料庫。正式輸出為 `dist/`，不再是 CRA 的 `build/`。`preview` 僅供本機檢查產物，不是正式伺服器，也不提供開發代理。正式部署需由反向代理將上述後端路徑（含 WebSocket 升級）導向 Go 後端，或設定 `VITE_API_URL` 並於後端配置允許的來源。