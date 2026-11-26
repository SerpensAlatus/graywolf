<script>
  import { onMount } from 'svelte';
  import PageHeader from '../components/PageHeader.svelte';

  let tab = $state('warnings');
  let warnings = $state([]);
  let transmissions = $state([]);
  let revisions = $state([]);
  let stats = $state({});
  let selected = $state('');
  let total = $state(0);
  let offset = $state(0);
  let loading = $state(false);
  let exporting = $state(false);
  let error = $state('');
  let detailError = $state('');
  let updated = $state('');
  let status = $state('');
  let level = $state('');
  let event = $state('');
  let from = $state('');
  let to = $state('');

  const limit = 50;

  const statusLabels = {
    active: 'Active',
    upcoming: 'Upcoming',
    expired: 'Expired',
    withdrawn: 'Withdrawn'
  };

  function date(value) {
    if (!value || value.startsWith('0001')) return '—';
    return new Date(value).toLocaleString('de-DE');
  }

  async function api(path) {
    const response = await fetch('/api/dwd/history' + path, {
      cache: 'no-store'
    });

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }

    return response.json();
  }

  function parameters() {
    const p = new URLSearchParams();

    if (status) p.set('status', status);
    if (level) p.set('level', level);
    if (event) p.set('event', event);
    if (from) p.set('from', from);
    if (to) p.set('to', to);

    return p;
  }

  async function refresh() {
    if (loading) return;

    loading = true;
    error = '';

    try {
      const p = parameters();
      p.set('limit', String(limit));
      p.set('offset', String(offset));

      const [archive, summary, tx] = await Promise.all([
        api('?' + p.toString()),
        api('/stats'),
        api('/tx?limit=100')
      ]);

      warnings = archive.warnings || [];
      total = archive.total || 0;
      stats = summary;
      transmissions = tx || [];
      updated = new Date().toLocaleTimeString('de-DE');

    } catch (e) {
      error = 'History unavailable: ' + e.message;
    } finally {
      loading = false;
    }
  }

  function applyFilters() {
    offset = 0;
    selected = '';
    revisions = [];
    refresh();
  }

  function resetFilters() {
    status = '';
    level = '';
    event = '';
    from = '';
    to = '';
    applyFilters();
  }

  async function details(row) {
    if (selected === row.id) {
      selected = '';
      return;
    }

    selected = row.id;
    revisions = [];
    detailError = '';

    try {
      const result = await api(
        '/revisions?id=' +
        encodeURIComponent(row.id) +
        '&limit=100'
      );

      if (selected === row.id) {
        revisions = result;
      }

    } catch (e) {
      if (selected === row.id) {
        detailError = e.message;
      }
    }
  }

  function revisionText(revision) {
    try {
      const raw = JSON.parse(revision.raw_json);
      return raw.description || raw.headline || '';
    } catch {
      return '';
    }
  }

  function page(direction) {
    if (loading) return;
    offset = Math.max(0, offset + direction * limit);
    selected = '';
    refresh();
  }

  async function exportCSV() {
    if (exporting) return;

    exporting = true;
    error = '';

    try {
      const p = parameters();
      const all = [];
      let current = 0;

      p.set('limit', '1000');

      while (true) {
        p.set('offset', String(current));

        const data = await api('?' + p.toString());
        const rows = data.warnings || [];

        all.push(...rows);
        current += rows.length;

        if (!rows.length || current >= data.total) break;
      }

      const fields = [
        'region_id',
        'region_name',
        'event',
        'level',
        'status',
        'start',
        'end',
        'first_seen',
        'last_seen',
        'cleared_at',
        'object_name',
        'headline',
        'description'
      ];

      function quote(value) {
        let text = String(value ?? '');

        // Protect spreadsheet applications from formulas.
        if (/^[\s]*[=+\-@]/.test(text)) {
          text = "'" + text;
        }

        return '"' + text.replace(/"/g, '""') + '"';
      }

      const lines = [
        fields.map(quote).join(';'),
        ...all.map(row =>
          fields.map(key => quote(row[key])).join(';')
        )
      ];

      const blob = new Blob(
        ['\uFEFF' + lines.join('\r\n')],
        { type: 'text/csv;charset=utf-8;' }
      );

      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');

      link.href = url;
      link.download =
        'DWD-History-' +
        new Date().toISOString().slice(0, 10) +
        '.csv';

      document.body.appendChild(link);
      link.click();
      link.remove();

      setTimeout(() => URL.revokeObjectURL(url), 1000);

    } catch (e) {
      error = 'CSV export failed: ' + e.message;
    } finally {
      exporting = false;
    }
  }

  onMount(() => {
    refresh();

    const timer = setInterval(refresh, 60000);

    return () => clearInterval(timer);
  });
</script>

<PageHeader
  title="DWD Weather History"
  subtitle="Weather warning archive and APRS transmission history"
/>

<div class="history-page">

  <div class="toolbar">
    <a href="#/preferences/dwd">DWD Settings</a>

    <div class="toolbar-actions">
      <span class="muted">
        {updated ? 'Updated: ' + updated : ''}
      </span>

      <button onclick={refresh} disabled={loading}>
        {loading ? 'Loading...' : 'Refresh'}
      </button>

      <button onclick={exportCSV} disabled={exporting}>
        {exporting ? 'Exporting...' : 'Export CSV'}
      </button>
    </div>
  </div>

  {#if error}
    <div class="error-box">{error}</div>
  {/if}

  <div class="stats-grid">

    <div class="stat">
      <span>Active warnings</span>
      <strong class="warning">{stats.active ?? '—'}</strong>
    </div>

    <div class="stat">
      <span>Upcoming warnings</span>
      <strong>{stats.upcoming ?? '—'}</strong>
    </div>

    <div class="stat">
      <span>Total warnings</span>
      <strong>{stats.total ?? '—'}</strong>
    </div>

    <div class="stat">
      <span>Last 30 days</span>
      <strong>{stats.last_30_days ?? '—'}</strong>
    </div>

    <div class="stat">
      <span>TX dispatched</span>
      <strong class="success">
        {stats.tx_dispatched ?? '—'}
      </strong>
    </div>

    <div class="stat">
      <span>TX errors</span>
      <strong class="danger">{stats.tx_errors ?? '—'}</strong>
    </div>

  </div>

  <div class="tabs">
    <button class:active={tab === 'warnings'}
      onclick={() => tab = 'warnings'}>
      Warning History
    </button>

    <button class:active={tab === 'statistics'}
      onclick={() => tab = 'statistics'}>
      Statistics
    </button>

    <button class:active={tab === 'tx'}
      onclick={() => tab = 'tx'}>
      APRS TX Log
    </button>
  </div>

  {#if tab === 'warnings'}

    <div class="panel">

      <div class="filters">

        <label>
          Status
          <select bind:value={status} disabled={loading}>
            <option value="">All statuses</option>
            <option value="active">Active</option>
            <option value="upcoming">Upcoming</option>
            <option value="expired">Expired</option>
            <option value="withdrawn">Withdrawn</option>
          </select>
        </label>

        <label>
          Warning level
          <select bind:value={level} disabled={loading}>
            <option value="">All levels</option>
            {#each [1, 2, 3, 4] as n}
              <option value={String(n)}>Level {n}</option>
            {/each}
          </select>
        </label>

        <label>
          Event
          <select bind:value={event} disabled={loading}>
            <option value="">All events</option>
            {#each stats.by_event || [] as item}
              <option value={item.event}>{item.event}</option>
            {/each}
          </select>
        </label>

        <label>
          From (UTC)
          <input type="date" bind:value={from}
            disabled={loading} />
        </label>

        <label>
          To (UTC)
          <input type="date" bind:value={to}
            disabled={loading} />
        </label>

        <div class="filter-actions">
          <button onclick={applyFilters} disabled={loading}>
            Apply
          </button>
          <button onclick={resetFilters} disabled={loading}>
            Reset
          </button>
        </div>

      </div>

      <p class="muted result-count">
        {total} matching warnings
      </p>

      <div class="warning-list">

        {#each warnings as row (row.id)}

          <div class="warning-item">

            <button class="warning-row"
              aria-expanded={selected === row.id}
              onclick={() => details(row)}>

              <span class={'level level-' + row.level}>
                L{row.level}
              </span>

              <span class="event-info">
                <strong>{row.event}</strong>
                <small>
                  {row.region_name || row.region_id}
                  · {date(row.start)}
                </small>
              </span>

              <span class={'status ' + row.status}>
                {statusLabels[row.status] || row.status}
              </span>

              <span>{selected === row.id ? '−' : '+'}</span>

            </button>

            {#if selected === row.id}

              <div class="details">

                <h3>{row.headline}</h3>
                <p class="description">{row.description}</p>

                <dl>
                  <dt>Valid from</dt>
                  <dd>{date(row.start)}</dd>
                  <dt>Valid until</dt>
                  <dd>{date(row.end)}</dd>
                  <dt>First received</dt>
                  <dd>{date(row.first_seen)}</dd>
                  <dt>Last received</dt>
                  <dd>{date(row.last_seen)}</dd>
                  <dt>Cleared</dt>
                  <dd>{date(row.cleared_at)}</dd>
                  <dt>APRS object</dt>
                  <dd>{row.object_name}</dd>
                </dl>

                <h3>Revision history</h3>

                {#if detailError}
                  <p class="danger">{detailError}</p>
                {/if}

                {#each revisions as revision}
                  <div class="revision">
                    <strong>{date(revision.timestamp)}</strong>
                    <span class="muted">
                      {statusLabels[revision.status] ||
                        revision.status}
                    </span>
                    <p>{revisionText(revision)}</p>
                  </div>
                {/each}

              </div>

            {/if}

          </div>

        {:else}

          <p class="empty">
            {loading ? 'Loading warnings...' :
              'No matching warnings in the archive.'}
          </p>

        {/each}

      </div>

      <div class="pagination">
        <button onclick={() => page(-1)}
          disabled={loading || offset === 0}>
          Previous
        </button>

        <span>
          {total ? offset + 1 : 0}
          – {Math.min(offset + limit, total)}
          / {total}
        </span>

        <button onclick={() => page(1)}
          disabled={loading || offset + limit >= total}>
          Next
        </button>
      </div>

    </div>

  {:else if tab === 'statistics'}

    <div class="panel">

      <h2>Warnings by event</h2>

      {#each stats.by_event || [] as item}

        <div class="chart-row">
          <span>{item.event}</span>
          <div class="bar-track">
            <div class="bar"
              style:width={
                100 * item.count /
                Math.max(
                  1,
                  ...(stats.by_event || []).map(e => e.count)
                ) + '%'
              }>
            </div>
          </div>
          <strong>{item.count}</strong>
        </div>

      {:else}
        <p class="empty">No statistics available yet.</p>
      {/each}

    </div>

    <div class="panel">

      <h2>Warnings by level</h2>

      {#each [1, 2, 3, 4] as n}

        {@const count =
          stats.by_level?.find(x => x.level === n)?.count || 0}

        <div class="chart-row">

          <span>Level {n}</span>

          <div class="bar-track">
            <div class={'bar level-' + n}
              style:width={
                100 * count /
                Math.max(
                  1,
                  ...(stats.by_level || []).map(x => x.count)
                ) + '%'
              }>
            </div>
          </div>

          <strong>{count}</strong>

        </div>

      {/each}

    </div>

  {:else if tab === 'tx'}

    <div class="panel">

      <h2>APRS Transmission Log</h2>
      <p class="muted">Latest 100 transmission attempts</p>

      <div class="table-wrap">

        <table>
          <thead>
            <tr>
              <th>Timestamp</th>
              <th>Object</th>
              <th>Reason</th>
              <th>Status</th>
              <th>Packet</th>
            </tr>
          </thead>

          <tbody>
            {#each transmissions as tx (tx.id)}
              <tr>
                <td>{date(tx.timestamp)}</td>
                <td>{tx.object_name}</td>
                <td>
                  {tx.reason}
                  {tx.kill ? ' / KILL' : ''}
                </td>
                <td class={
                  tx.status === 'error' ? 'danger' :
                  tx.status === 'dispatched' ? 'success' : ''
                }>
                  {tx.status}
                </td>
                <td class="packet">
                  {tx.packet}
                  {#if tx.error}
                    <p class="danger">{tx.error}</p>
                  {/if}
                </td>
              </tr>
            {:else}
              <tr>
                <td colspan="5">No transmissions recorded.</td>
              </tr>
            {/each}
          </tbody>
        </table>

      </div>

    </div>

  {/if}

</div>

<style>
  .history-page {
    padding: 20px;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .toolbar, .toolbar-actions, .pagination,
  .filter-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .toolbar {
    justify-content: space-between;
  }

  .stats-grid {
    display: grid;
    grid-template-columns:
      repeat(auto-fit, minmax(145px, 1fr));
    gap: 12px;
  }

  .stat, .panel {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 16px;
  }

  .stat span {
    color: var(--text-secondary);
    font-size: 12px;
  }

  .stat strong {
    display: block;
    font-size: 28px;
    margin-top: 6px;
  }

  .muted { color: var(--text-secondary); }
  .success { color: var(--success); }
  .danger { color: var(--error); }
  .warning { color: var(--warning); }

  button, input, select {
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    border-radius: 5px;
    color: var(--text-primary);
    padding: 8px 12px;
  }

  button { cursor: pointer; }
  button:hover { border-color: var(--accent); }

  button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .tabs {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
    border-bottom: 1px solid var(--border-color);
    padding-bottom: 10px;
  }

  .tabs button.active {
    border-color: var(--accent);
    background: var(--accent-bg);
    color: var(--accent);
  }

  .filters {
    display: grid;
    grid-template-columns:
      repeat(auto-fit, minmax(145px, 1fr));
    gap: 12px;
    align-items: end;
  }

  label {
    display: flex;
    flex-direction: column;
    gap: 5px;
    color: var(--text-secondary);
    font-size: 12px;
  }

  input, select { width: 100%; min-width: 0; }

  .result-count {
    margin: 16px 0 8px;
  }

  .warning-item {
    border-bottom: 1px solid var(--border-color);
  }

  .warning-row {
    display: flex;
    align-items: center;
    text-align: left;
    gap: 12px;
    width: 100%;
    background: transparent;
    border: none;
    border-radius: 0;
    padding: 14px 4px;
  }

  .warning-row:hover {
    background: var(--bg-hover);
  }

  .event-info { flex: 1; min-width: 0; }

  .event-info small {
    display: block;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .level {
    border-radius: 5px;
    padding: 7px 10px;
    color: #111;
    font-weight: bold;
    flex-shrink: 0;
  }

  .level-1 { background: #facc15; }
  .level-2 { background: #fb923c; }
  .level-3 { background: #ef4444; color: white; }
  .level-4 { background: #9333ea; color: white; }

  .status { font-size: 12px; }

  .status.active { color: var(--warning); }
  .status.upcoming { color: var(--accent); }
  .status.expired { color: var(--text-muted); }
  .status.withdrawn { color: var(--success); }

  .details {
    padding: 16px;
    margin-bottom: 12px;
    border-radius: 6px;
    background: var(--bg-primary);
    overflow-wrap: anywhere;
  }

  h2 { font-size: 16px; margin-bottom: 12px; }
  h3 { font-size: 14px; margin-bottom: 10px; }

  .description {
    white-space: pre-wrap;
    margin-bottom: 16px;
  }

  dl {
    display: grid;
    grid-template-columns: 150px 1fr;
    gap: 6px;
    margin-bottom: 20px;
  }

  dt { color: var(--text-secondary); }

  .revision {
    border-left: 2px solid var(--accent);
    padding: 10px 12px;
    margin: 10px 0;
    background: var(--bg-secondary);
  }

  .revision p {
    white-space: pre-wrap;
    margin-top: 6px;
  }

  .pagination {
    justify-content: space-between;
    margin-top: 16px;
  }

  .chart-row {
    display: grid;
    grid-template-columns: minmax(100px, 210px) 1fr 45px;
    gap: 12px;
    align-items: center;
    margin: 14px 0;
    font-size: 12px;
  }

  .bar-track {
    height: 20px;
    background: var(--bg-tertiary);
    border-radius: 4px;
    overflow: hidden;
  }

  .bar {
    height: 100%;
    background: var(--accent);
    border-radius: 4px;
  }

  .bar.level-1 { background: #facc15; }
  .bar.level-2 { background: #fb923c; }
  .bar.level-3 { background: #ef4444; }
  .bar.level-4 { background: #9333ea; }

  .table-wrap { overflow-x: auto; }

  table {
    border-collapse: collapse;
    width: 100%;
    font-size: 12px;
    margin-top: 12px;
  }

  th, td {
    text-align: left;
    padding: 10px;
    border-bottom: 1px solid var(--border-color);
    vertical-align: top;
  }

  th { color: var(--text-secondary); }

  .packet {
    min-width: 240px;
    overflow-wrap: anywhere;
  }

  .empty {
    text-align: center;
    color: var(--text-secondary);
    padding: 24px;
  }

  .error-box {
    border: 1px solid var(--error);
    color: var(--error);
    border-radius: 6px;
    padding: 12px;
  }

  @media (max-width: 600px) {
    .history-page { padding: 10px; }
    .panel { padding: 10px; }
    dl { grid-template-columns: 110px 1fr; }
    .chart-row {
      grid-template-columns: 110px 1fr 30px;
    }
    .warning-row { gap: 7px; }
  }
</style>
