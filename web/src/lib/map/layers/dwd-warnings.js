import maplibregl from 'maplibre-gl';

const REFRESH_MS = 5 * 60 * 1000;

function warningColor(props) {
  return props.status === 'cleared' ? '#16a34a' : '#dc2626';
}

function createPopup(feature) {
  const p = feature.properties || {};
  const root = document.createElement('div');
  root.style.cssText =
    'color:#222;min-width:220px;max-width:330px;line-height:1.5';

  const heading = document.createElement('strong');
  heading.textContent = p.event || p.headline || 'DWD-Wetterwarnung';
  heading.style.fontSize = '15px';
  root.appendChild(heading);

  const addLine = (label, value) => {
    if (value === undefined || value === null || value === '') return;
    const div = document.createElement('div');
    const key = document.createElement('strong');
    key.textContent = `${label}: `;
    div.append(key, document.createTextNode(String(value)));
    root.appendChild(div);
  };

  addLine('Gebiet', p.region_name || p.region_id);
  addLine('Status', p.status === 'cleared'
    ? 'Entwarnung' : 'Aktive Warnung');
  addLine('Warnstufe', p.level ?? p.severity);
  addLine('Entwarnung seit', p.cleared_at);
  addLine('Sichtbar bis', p.remove_at);
  addLine('Beginn', p.start);
  addLine('Ende', p.end);
  addLine('APRS-Objekt', p.object_name);

  if (p.description) {
    const description = document.createElement('p');
    description.textContent = String(p.description);
    description.style.whiteSpace = 'pre-wrap';
    root.appendChild(description);
  }

  return root;
}

export function mountDWDWarningsLayer(map, { visible = true } = {}) {
  const markers = new Map();
  let enabled = Boolean(visible);
  let destroyed = false;
  let busy = false;

  function clear() {
    for (const marker of markers.values()) marker.remove();
    markers.clear();
  }

  function render(features) {
    if (destroyed) return;
    const nextIDs = new Set();

    for (const feature of features) {
      if (feature?.geometry?.type !== 'Point') continue;

      const coordinates = feature.geometry.coordinates;
      if (!Array.isArray(coordinates) || coordinates.length < 2) continue;

      const [lon, lat] = coordinates.map(Number);
      if (!Number.isFinite(lon) || !Number.isFinite(lat)) continue;
      if (lat < -90 || lat > 90 || lon < -180 || lon > 180) continue;

      const id = String(feature.id || feature.properties?.object_name || '');
      if (!id) continue;
      nextIDs.add(id);

      const old = markers.get(id);
      if (old) {
        old.remove();
        markers.delete(id);
      }

      const el = document.createElement('button');
      el.type = 'button';
      el.title = String(
        feature.properties?.event ||
        feature.properties?.headline ||
        'DWD-Wetterwarnung'
      );
      el.setAttribute('aria-label', el.title);
      el.textContent = feature.properties?.status === 'cleared'
        ? '✓' : '!';
      el.style.cssText = `
        width:42px;
        height:42px;
        border-radius:50%;
        border:2px solid white;
        background:${warningColor(feature.properties || {})};
        color:#fff;
        font-size:29px;
        font-weight:bold;
        cursor:pointer;
        box-shadow:0 2px 9px #0009;
        display:flex;
        align-items:center;
        justify-content:center;
      `;

      const popup = new maplibregl.Popup({
        offset: 22,
        maxWidth: '360px'
      }).setDOMContent(createPopup(feature));

      const marker = new maplibregl.Marker({
        element: el,
        anchor: 'bottom'
      })
        .setLngLat([lon, lat])
        .setPopup(popup)
        .addTo(map);

      markers.set(id, marker);
    }

    for (const [id, marker] of markers) {
      if (!nextIDs.has(id)) {
        marker.remove();
        markers.delete(id);
      }
    }
  }

  async function refresh() {
    if (destroyed || !enabled || busy) return;
    busy = true;

    try {
      const configResponse = await fetch('/api/dwd/config', {
        cache: 'no-store'
      });
      if (!configResponse.ok) {
        throw new Error(`DWD config HTTP ${configResponse.status}`);
      }

      const config = await configResponse.json();

      if (!config.enabled || !config.show_map) {
        clear();
        return;
      }

      const response = await fetch('/api/dwd/geojson', {
        cache: 'no-store'
      });

      if (!response.ok) {
        throw new Error(`DWD GeoJSON HTTP ${response.status}`);
      }

      const geojson = await response.json();
      if (geojson.type !== 'FeatureCollection' ||
          !Array.isArray(geojson.features)) {
        throw new Error('Invalid DWD GeoJSON');
      }

      render(geojson.features);
    } catch (error) {
      console.warn('[DWD map]', error);
      // Keep existing markers on a transient network failure.
    } finally {
      busy = false;
    }
  }

  const timer = setInterval(refresh, REFRESH_MS);
  refresh();

  return {
    refresh,

    setVisible(value) {
      enabled = Boolean(value);

      for (const marker of markers.values()) {
        marker.getElement().style.display =
          enabled ? 'flex' : 'none';
      }

      if (enabled) refresh();
    },

    destroy() {
      destroyed = true;
      clearInterval(timer);
      clear();
    }
  };
}
