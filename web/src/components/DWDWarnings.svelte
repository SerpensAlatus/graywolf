<script>
  import { onMount } from 'svelte';
  import { api } from '../lib/api.js';

  let warnings = $state([]);
  let fetchedAt = $state(null);
  let loading = $state(true);
  let error = $state('');
  let lastSuccess = $state(false);
  let txEnabled = $state(false);

  function iconFor(event) {
    const text = (event || '').toUpperCase();

    if (text.includes('GEWITTER')) return '⛈️';
    if (text.includes('GLÄTTE')) return '🧊';
    if (text.includes('EIS')) return '🧊';
    if (text.includes('SCHNEE')) return '🌨️';
    if (text.includes('FROST')) return '❄️';
    if (text.includes('REGEN')) return '🌧️';
    if (text.includes('HOCHWASSER')) return '🌊';
    if (text.includes('NEBEL')) return '🌫️';
    if (text.includes('HITZE')) return '🌡️';
    if (text.includes('WIND')) return '🌬️';
    if (text.includes('STURM')) return '🌬️';
    if (text.includes('ORKAN')) return '🌬️';

    return '⚠️';
  }

  function levelLabel(level) {
    return {
      1: 'Wetterwarnung',
      2: 'Markantes Wetter',
      3: 'Unwetter',
      4: 'Extremes Unwetter'
    }[level] || 'Wetterwarnung';
  }

  function formatTime(value) {
    if (!value) return '—';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '—';

    return date.toLocaleString('de-DE', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  }

  async function loadWarnings() {
    try {
      const result = await api.get('/dwd/warnings');

      if (!result || !Array.isArray(result.warnings)) {
        throw new Error('Invalid DWD response');
      }

      warnings = result.warnings;
      txEnabled = result.tx_enabled === true;
      fetchedAt = result.fetched_at;
      lastSuccess = true;
      error = '';
    } catch (e) {
      error = 'DWD-Daten momentan nicht erreichbar.';
      // Do not show cached warnings as current.
      lastSuccess = false;
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadWarnings();

    // The backend caches DWD data for five minutes.
    const timer = setInterval(loadWarnings, 60000);

    return () => clearInterval(timer);
  });
</script>

<section class="dwd-card" aria-label="DWD Wetterwarnungen">
  <div class="dwd-header">
    <div>
      <h2>🌦️ DWD Wetterwarnungen</h2>
      <span class="dwd-region">Landkreis Unterallgäu</span>
    </div>

    <div class="dwd-header-actions">
    {#if error}
      <span class="dwd-badge dwd-error">Fehler</span>
    {:else if loading}
      <span class="dwd-badge">Laden ...</span>
    {:else if warnings.length}
      <span class="dwd-badge dwd-active">
        {warnings.length} aktiv
      </span>
    {:else}
      <span class="dwd-badge dwd-clear">Keine Warnung</span>
    {/if}

    <a class="dwd-history-button" href="#/dwd-history">
      ◷ Historie
    </a>
    </div>
  </div>

  {#if error}
    <div class="dwd-message dwd-failure" role="alert">
      ⚠️ {error}
    </div>
  {:else if loading}
    <div class="dwd-message">
      Wetterwarnungen werden geladen ...
    </div>
  {:else if lastSuccess && warnings.length === 0}
    <div class="dwd-message">
      ✅ Derzeit keine aktiven DWD-Warnungen
      für das Unterallgäu.
    </div>
  {:else}
    <div class="dwd-list">
      {#each warnings as warning, index (warning.object_name + '-' + index)}
        <article class="dwd-warning"
          class:severe={warning.level >= 3}
          class:extreme={warning.level >= 4}>

          <div class="dwd-warning-header">
            <span class="dwd-icon">
              {iconFor(warning.event)}
            </span>

            <div class="dwd-warning-title">
              <strong>{warning.event}</strong>
              <small>{levelLabel(warning.level)}</small>
            </div>

            <span class="dwd-level">
              Stufe {warning.level}
            </span>
          </div>

          {#if warning.headline}
            <div class="dwd-headline">
              {warning.headline}
            </div>
          {/if}

          {#if warning.description}
            <p class="dwd-description">
              {warning.description}
            </p>
          {/if}

          <div class="dwd-times">
            <span>Beginn: {formatTime(warning.start)}</span>
            <span>Ende: {formatTime(warning.end)}</span>
          </div>

          <div class="dwd-object">
            APRS-Objekt: {warning.object_name}
            · Symbol: {warning.symbol}
          </div>
        </article>
      {/each}
    </div>
  {/if}

  <div class="dwd-footer">
    <span>
      Letzte DWD-Abfrage:
      {formatTime(fetchedAt)}
    </span>
    <span class:tx-online={lastSuccess && txEnabled}>
      APRS-TX: {lastSuccess
        ? (txEnabled ? 'RF aktiv' : 'RF nicht freigegeben')
        : 'Status unbekannt'}
    </span>
  </div>
</section>

<style>
  .dwd-card {
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    background: var(--color-surface);
    padding: 18px;
    margin-bottom: 16px;
    color: var(--color-text);
  }

  .dwd-header,
  .dwd-warning-header,
  .dwd-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .dwd-header {
    margin-bottom: 16px;
  }

  .dwd-header-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: 10px;
  }

  .dwd-history-button {
    display: inline-flex;
    align-items: center;
    padding: 6px 12px;
    border: 1px solid var(--color-primary);
    border-radius: 5px;
    color: var(--color-primary);
    font-size: 12px;
    text-decoration: none;
    white-space: nowrap;
  }

  .dwd-history-button:hover {
    background: var(--color-primary-muted);
    color: var(--color-primary);
  }

  .tx-online {
    color: var(--color-success);
  }

  .dwd-header h2 {
    margin: 0 0 4px;
    font-size: 18px;
  }

  .dwd-region,
  .dwd-footer,
  .dwd-times,
  .dwd-object {
    color: var(--color-text-muted);
    font-size: 12px;
  }

  .dwd-badge {
    border-radius: 20px;
    padding: 5px 11px;
    background: var(--color-border);
    font-size: 12px;
    white-space: nowrap;
  }

  .dwd-active {
    background: #a8751430;
    color: #dca63e;
  }

  .dwd-clear {
    background: #267d5030;
    color: #42be85;
  }

  .dwd-error {
    background: #b4231830;
    color: #f47a70;
  }

  .dwd-message {
    padding: 18px;
    text-align: center;
  }

  .dwd-failure {
    color: #f47a70;
  }

  .dwd-list {
    display: grid;
    gap: 12px;
  }

  .dwd-warning {
    padding: 15px;
    border: 1px solid #b78b3660;
    border-left: 4px solid #d9a441;
    border-radius: 8px;
    background: #b78b360c;
  }

  .dwd-warning.severe {
    border-left-color: #e65b32;
  }

  .dwd-warning.extreme {
    border-left-color: #c92838;
  }

  .dwd-icon {
    font-size: 30px;
  }

  .dwd-warning-title {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .dwd-warning-title small {
    color: var(--color-text-muted);
  }

  .dwd-level {
    font-size: 12px;
    font-weight: bold;
    white-space: nowrap;
  }

  .dwd-headline {
    font-weight: 600;
    margin-top: 14px;
  }

  .dwd-description {
    font-size: 13px;
    line-height: 1.6;
    white-space: pre-line;
  }

  .dwd-times {
    display: flex;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 12px;
  }

  .dwd-object {
    margin-top: 12px;
    font-family: monospace;
  }

  .dwd-footer {
    border-top: 1px solid var(--color-border);
    padding-top: 12px;
    margin-top: 16px;
    flex-wrap: wrap;
  }

  @media (max-width: 600px) {
    .dwd-header {
      align-items: flex-start;
    }
    .dwd-times {
      flex-direction: column;
    }
  }
</style>
