<script>
  import { onMount } from 'svelte';
  import PageHeader from '../components/PageHeader.svelte';

  const defaults = {
    enabled: true,
    region_id: '109778000',
    min_level: 2,
    interval_min: 5,
    show_dashboard: true,
    show_map: true,
    tx_mode: 'off',
    tx_channel: 0,
    kill_objects: true,
    clear_retention_hours: 24,
    tx_repeat_min: 30,
    tx_max_per_cycle: 2,
    tx_path: ''
  };

  let config = $state({ ...defaults });
  let regions = $state([]);
  let loading = $state(true);
  let saving = $state(false);
  let error = $state('');
  let success = $state('');

  onMount(async () => {
    try {
      const response = await fetch('/dwd-regions.json');
      if (response.ok) regions = await response.json();
    } catch (e) {
      console.warn('DWD region list unavailable', e);
    }
  });

  onMount(async () => {
    try {
      const response = await fetch('/api/dwd/config');
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      config = { ...defaults, ...await response.json() };
    } catch (e) {
      error = `Einstellungen konnten nicht geladen werden: ${e.message}`;
    } finally {
      loading = false;
    }
  });

  async function save() {
    saving = true;
    error = '';
    success = '';
    try {
      const response = await fetch('/api/dwd/config', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config)
      });
      if (!response.ok) throw new Error(await response.text());
      config = await response.json();
      success = 'Einstellungen dauerhaft gespeichert.';
    } catch (e) {
      error = `Speichern fehlgeschlagen: ${e.message}`;
    } finally {
      saving = false;
    }
  }

  let testing = $state(false);
  let testStatus = $state('');

  async function sendTest(kill) {
    testing = true;
    testStatus = '';

    try {
      const response = await fetch('/api/dwd/test', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ kill })
      });

      if (!response.ok) {
        throw new Error(await response.text());
      }

      testStatus = kill
        ? 'Kill-Objekt an TX-Backend uebergeben.'
        : 'Testobjekt an TX-Backend uebergeben.';
    } catch (e) {
      testStatus = 'TX-Test: ' + e.message;
    } finally {
      testing = false;
    }
  }
</script>

<div style="padding: 12px 20px;">
  <a href="#/dwd-history">
    Open DWD Weather History →
  </a>
</div>


<PageHeader
  title="DWD Weather Alerts"
  subtitle="Wetterwarnungen und APRS-Objekte konfigurieren"
/>

{#if loading}
  <p>Lade Einstellungen...</p>
{:else}
  <div class="dwd-settings">
    <section>
      <h3>Allgemein</h3>

      <label class="check">
        <input type="checkbox" bind:checked={config.enabled} />
        DWD-Wetterwarnungen aktivieren
      </label>

      <label>
        DWD-Warngebiet-ID
        <input
          type="text"
          list="dwd-region-options"
          bind:value={config.region_id}
          placeholder="Landkreis suchen oder WarnCellID eingeben"
        />
        <datalist id="dwd-region-options">
          {#each regions as area (area.id)}
            <option value={area.id} label={area.name}></option>
          {/each}
        </datalist>
        <small>Gebiets-ID eingeben oder aus der Liste wählen.</small>
      </label>
      <small>Landkreis Unterallgäu: 109778000</small>

      <label>
        Mindestwarnstufe
        <select bind:value={config.min_level}>
          <option value={1}>Stufe 1</option>
          <option value={2}>Stufe 2</option>
          <option value={3}>Stufe 3</option>
          <option value={4}>Stufe 4</option>
        </select>
      </label>

      <label>
        Abfrageintervall
        <select bind:value={config.interval_min}>
          <option value={5}>5 Minuten</option>
          <option value={10}>10 Minuten</option>
          <option value={15}>15 Minuten</option>
          <option value={30}>30 Minuten</option>
          <option value={60}>60 Minuten</option>
        </select>
      </label>
    </section>

    <section>
      <h3>Darstellung</h3>
      <label class="check">
        <input type="checkbox" bind:checked={config.show_dashboard} />
        Warnungen im Dashboard anzeigen
      </label>
      <label class="check">
        <input type="checkbox" bind:checked={config.show_map} />
        Warnungen auf der Live Map anzeigen
      </label>
    </section>

    <section>
      <h3>APRS-Aussendung</h3>
      <p class="hint">
        RF-Aussendungen erfolgen automatisch bei aktivierter
        serverseitiger RF-Freigabe.
        APRS-IS ist noch nicht implementiert.
      </p>

      <label>
        Gewünschter Sendemodus
        <select bind:value={config.tx_mode}>
          <option value="off">Aus – nur Anzeige</option>
          <option value="rf">RF</option>
          <option value="is">APRS-IS</option>
          <option value="both">RF und APRS-IS</option>
        </select>
      </label>

      <label>
        RF-Kanal-ID
        <input
          type="number"
          min="0"
          bind:value={config.tx_channel}
          disabled={config.tx_mode === 'off' || config.tx_mode === 'is'}
        />
      </label>

      <label>
        Digipeater-Pfad
        <select bind:value={config.tx_path}>
          <option value="">Direkt (kein Pfad)</option>
          <option value="WIDE1-1">WIDE1-1</option>
          <option value="WIDE2-1">WIDE2-1</option>
          <option value="WIDE1-1,WIDE2-1">WIDE1-1,WIDE2-1</option>
        </select>
      </label>

      <label>
        Wiederholungsintervall RF
        <select bind:value={config.tx_repeat_min}>
          <option value={30}>30 Minuten</option>
          <option value={60}>60 Minuten</option>
          <option value={90}>90 Minuten</option>
          <option value={120}>120 Minuten</option>
          <option value={180}>180 Minuten</option>
        </select>
      </label>

      <label>
        Maximale Aussendungen pro Zyklus
        <select bind:value={config.tx_max_per_cycle}>
          <option value={1}>1 Paket</option>
          <option value={2}>2 Pakete</option>
        </select>
      </label>

      <label class="check">
        <input type="checkbox" bind:checked={config.kill_objects} />
        Abgelaufene Objekte deaktivieren
      </label>
    </section>


    <section>
      <h3>APRS-Funktionstest</h3>

      <p class="hint">
        Manuelles Testobjekt im ausgewaehlten Warngebiet.
        Keine echte Wetterwarnung, keine automatische Wiederholung.
        Verwendet die gespeicherten RF-Einstellungen.
        Zwischen Aussendungen mindestens 30 Sekunden warten.
      </p>

      <button class="save"
        onclick={() => sendTest(false)}
        disabled={testing || saving}>
        RF-Testobjekt aussenden
      </button>

      <button class="save"
        onclick={() => sendTest(true)}
        disabled={testing || saving}>
        Testobjekt zurueckziehen
      </button>

      {#if testStatus}
        <p role="status">{testStatus}</p>
      {/if}
    </section>

    <section>
      <h3>Entwarnung und Warnhistorie</h3>

      <label>
        Sichtbarkeit nach Warnungsende
        <select bind:value={config.clear_retention_hours}>
          <option value={0}>Sofort entfernen</option>
          <option value={1}>1 Stunde</option>
          <option value={3}>3 Stunden</option>
          <option value={6}>6 Stunden</option>
          <option value={12}>12 Stunden</option>
          <option value={24}>24 Stunden (Standard)</option>
          <option value={48}>48 Stunden</option>
          <option value={72}>72 Stunden</option>
        </select>
      </label>

      <p style="color:#ef4444;font-weight:bold">
        ⚠ Aktive Wetterwarnung
      </p>

      <p style="color:#22c55e;font-weight:bold">
        ✓ Entwarnung
      </p>

      <small>
        Aufbewahrungsdauer fuer aufgehobene Warnungen.
        Automatische Entfernung nach Ablauf der Frist.
      </small>
    </section>

    {#if error}
      <p class="error" role="alert">{error}</p>
    {/if}
    {#if success}
      <p class="success" role="status">{success}</p>
    {/if}

    <button
      class="save"
      onclick={save}
      disabled={saving || loading}
    >
      {saving ? 'Speichere...' : 'Einstellungen speichern'}
    </button>
  </div>
{/if}

<style>
.dwd-settings { max-width: 780px; }
  section {
    margin: 18px 0;
    padding: 20px;
    border: 1px solid var(--border-color, #ddd);
    border-radius: 8px;
  }
  h3 { margin: 0 0 20px; }
  label {
    display: flex;
    flex-direction: column;
    gap: 7px;
    margin: 14px 0;
    font-size: 14px;
  }
  label.check {
    flex-direction: row;
    align-items: center;
    gap: 10px;
  }
  input:not([type="checkbox"]), select {
    width: 100%;
    max-width: 390px;
    padding: 9px;
    border: 1px solid #aaa;
    border-radius: 5px;
    background: var(--surface, #fff);
    color: inherit;
  }
  .hint, small { opacity: 0.75; font-size: 12px; }
  .save {
    padding: 11px 20px;
    border: none;
    border-radius: 6px;
    background: #bf6b13;
    color: white;
    cursor: pointer;
  }
  .save:disabled { opacity: 0.5; }
  .error { color: #c33; }
  .success { color: #23833c; }

.dwd-settings input:not([type="checkbox"]),
  .dwd-settings select {
    background: #191919;
    color: #e9e9e9;
    border: 1px solid #555;
    color-scheme: dark;
  }

  .dwd-settings input:focus,
  .dwd-settings select:focus {
    border-color: #d17a23;
    outline: 1px solid #d17a23;
  }

  .dwd-settings input:disabled {
    background: #292929;
    color: #888;
    cursor: not-allowed;
  }

  .dwd-settings option {
    background: #191919;
    color: #e9e9e9;
  }

.dwd-settings input:not([type="checkbox"]),
  .dwd-settings select {
    background-color: #202020 !important;
    color: #ffffff !important;
    border: 1px solid #666 !important;
    -webkit-text-fill-color: #ffffff;
    color-scheme: dark;
  }

  .dwd-settings select option {
    background-color: #202020;
    color: #ffffff;
  }

  .dwd-settings input:disabled {
    background-color: #303030 !important;
    color: #aaaaaa !important;
    -webkit-text-fill-color: #aaaaaa;
  }
</style>
