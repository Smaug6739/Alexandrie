<template>
  <section class="bento-section">
    <div class="section-header">
      <h2 class="section-title">{{ t('landing.bento.title') }}</h2>
      <p class="section-subtitle">{{ t('landing.bento.subtitle') }}</p>
    </div>

    <div class="bento-grid">
      <!-- Large Feature Card - Markdown Editor -->
      <div class="bento-card card-large card-editor">
        <div class="card-content">
          <div class="card-icon">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z" />
              <polyline points="14 2 14 8 20 8" />
              <line x1="16" y1="13" x2="8" y2="13" />
              <line x1="16" y1="17" x2="8" y2="17" />
              <line x1="10" y1="9" x2="8" y2="9" />
            </svg>
          </div>
          <h3>{{ t('landing.bento.editor.heading') }}</h3>
          <p>{{ t('landing.bento.editor.description') }}</p>
        </div>
        <div class="card-visual">
          <div class="editor-preview">
            <div class="editor-line">
              <span class="syntax-heading"># </span>
              <span class="syntax-text">{{ t('landing.bento.editor.sampleHeading') }}</span>
            </div>
            <div class="editor-line">
              <span class="syntax-text">{{ t('landing.bento.editor.sampleMarkdown') }}</span>
            </div>
            <div class="editor-line">
              <span class="syntax-code">`code`</span>
              <span class="syntax-text">{{ t('landing.bento.editor.sampleText') }}</span>
              <span class="syntax-link">[links]()</span>
            </div>
            <div class="editor-line">
              <span class="syntax-list">- </span>
              <span class="syntax-text">{{ t('landing.bento.editor.sampleList') }}</span>
            </div>
            <div class="cursor"></div>
          </div>
        </div>
      </div>

      <!-- Tall Card - Organization -->
      <div class="bento-card card-tall card-organize">
        <div class="card-content">
          <div class="card-icon">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />
            </svg>
          </div>
          <h3>{{ t('landing.bento.organization.heading') }}</h3>
          <p>{{ t('landing.bento.organization.description') }}</p>
        </div>
        <div class="card-visual">
          <div class="folder-tree">
            <div class="folder-item">
              <span class="folder-icon"><Icon name="folder" fill="var(--orange)" /></span>
              <span>{{ t('landing.bento.organizationSamples.projects') }}</span>
            </div>
            <div class="folder-item nested">
              <span class="folder-icon"><Icon name="file" fill="var(--primary)" /></span>
              <span>{{ t('landing.bento.organizationSamples.roadmap') }}</span>
            </div>
            <div class="folder-item nested">
              <span class="folder-icon"><Icon name="file" fill="var(--primary)" /></span>
              <span>{{ t('landing.bento.organizationSamples.ideas') }}</span>
            </div>
            <div class="folder-item">
              <span class="folder-icon"><Icon name="folder" fill="var(--orange)" /></span>
              <span>{{ t('landing.bento.organizationSamples.knowledgeBase') }}</span>
            </div>
            <div class="folder-item nested">
              <span class="folder-icon"><Icon name="folder" fill="var(--orange)" /></span>
              <span>{{ t('landing.bento.organizationSamples.development') }}</span>
            </div>
            <div class="folder-item nested-2">
              <span class="folder-icon"><Icon name="file" fill="var(--primary)" /></span>
              <span>{{ t('landing.bento.organizationSamples.reactTips') }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Medium Card - Real-time Collab -->
      <div class="bento-card card-medium card-collab">
        <div class="card-content">
          <div class="card-icon">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
              <circle cx="9" cy="7" r="4" />
              <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
              <path d="M16 3.13a4 4 0 0 1 0 7.75" />
            </svg>
          </div>
          <h3>{{ t('landing.bento.collaboration.heading') }}</h3>
          <p>{{ t('landing.bento.collaboration.description') }}</p>
        </div>
        <div class="card-visual">
          <div class="collab-avatars">
            <div class="avatar-stack">
              <img src="https://i.pravatar.cc/40?img=1" alt="User 1" />
              <img src="https://i.pravatar.cc/40?img=2" alt="User 2" />
              <img src="https://i.pravatar.cc/40?img=3" alt="User 3" />
              <span class="avatar-more">+2</span>
            </div>
            <span class="editing-text">{{ t('landing.bento.collaboration.editing') }}</span>
          </div>
        </div>
      </div>

      <!-- Small Card - CDN -->
      <div class="bento-card card-small card-cdn">
        <div class="card-icon">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <rect x="3" y="3" width="18" height="18" rx="2" ry="2" />
            <circle cx="8.5" cy="8.5" r="1.5" />
            <polyline points="21 15 16 10 5 21" />
          </svg>
        </div>
        <h3>{{ t('landing.bento.cdn.heading') }}</h3>
        <p>{{ t('landing.bento.cdn.description') }}</p>
      </div>

      <!-- Small Card - Themes -->
      <div class="bento-card card-small card-themes">
        <div class="card-icon">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="5" />
            <path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42" />
          </svg>
        </div>
        <h3>{{ t('landing.bento.themes.heading') }}</h3>
        <p>{{ t('landing.bento.themes.description') }}</p>
        <p>{{ t('landing.bento.themes.extra') }}</p>
      </div>

      <!-- Wide Card - Search -->
      <div class="bento-card card-wide card-search">
        <div class="card-content">
          <div class="card-icon">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8" />
              <path d="M21 21l-4.35-4.35" />
            </svg>
          </div>
          <h3>{{ t('landing.bento.search.heading') }}</h3>
          <p>{{ t('landing.bento.search.description') }}</p>
        </div>
        <div class="card-visual">
          <div class="search-demo">
            <div class="search-input">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="11" cy="11" r="8" />
                <path d="M21 21l-4.35-4.35" />
              </svg>
              <span>{{ t('landing.bento.search.input') }}</span>
              <span class="kbd">⌘K</span>
            </div>
            <div class="search-results">
              <div class="search-result">
                <span class="result-icon"><Icon name="file" fill="var(--primary)" /></span>
                <div class="result-content">
                  <span class="result-title">{{ t('landing.bento.searchResults.reactHooksGuide') }}</span>
                  <span class="result-path">{{ t('landing.bento.searchResults.path1') }}</span>
                </div>
              </div>
              <div class="search-result">
                <span class="result-icon"><Icon name="file" fill="var(--primary)" /></span>
                <div class="result-content">
                  <span class="result-title">{{ t('landing.bento.searchResults.customHooks') }}</span>
                  <span class="result-path">{{ t('landing.bento.searchResults.path2') }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Medium Card - Publish -->
      <div class="bento-card card-medium card-publish">
        <div class="card-content">
          <div class="card-icon">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8" />
              <polyline points="16 6 12 2 8 6" />
              <line x1="12" y1="2" x2="12" y2="15" />
            </svg>
          </div>
          <h3>{{ t('landing.bento.publish.heading') }}</h3>
          <p>{{ t('landing.bento.publish.description') }}</p>
        </div>
        <div class="card-visual">
          <div class="publish-preview">
            <div class="url-bar">
              <span class="lock">🔒</span>
              <span>{{ t('landing.bento.publish.url') }}</span>
            </div>
            <div class="status-badge published">
              <span class="dot"></span>
              {{ t('landing.bento.publish.status') }}
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
const { t } = useI18n();
</script>

<style scoped lang="scss">
.bento-section {
  max-width: 1400px;
  margin: 0 auto;
  padding: 6rem 2rem;
}

.section-header {
  margin-bottom: 4rem;
  text-align: center;
}

.section-title {
  margin-bottom: 1rem;
  font-size: clamp(2rem, 4vw, 3rem);
  font-weight: 800;
  letter-spacing: -0.02em;
}

.section-subtitle {
  max-width: 500px;
  margin: 0 auto;
  font-size: 1.125rem;
  color: var(--text-secondary);
}

.bento-grid {
  display: grid;
  grid-template-rows: repeat(3, auto);
  grid-template-columns: repeat(4, 1fr);
  gap: 1.25rem;
}

.bento-card {
  position: relative;
  padding: 1.5rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-xl);
  background: var(--surface-base);
  transition:
    border-color $transition-slow cubic-bezier(0.4, 0, 0.2, 1),
    box-shadow $transition-slow cubic-bezier(0.4, 0, 0.2, 1),
    transform $transition-slow cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;

  &:hover {
    border-color: var(--primary);
    box-shadow: var(--shadow-xl);
    transform: translateY(-4px);
  }

  .card-icon {
    display: flex;
    justify-content: center;
    align-items: center;
    width: 48px;
    height: 48px;
    margin-bottom: 1rem;
    border-radius: var(--radius-lg);
    color: var(--primary);
    background: var(--surface-raised);
  }

  h3 {
    margin-bottom: 0.5rem;
    font-size: 1.125rem;
    font-weight: 700;
  }

  p {
    font-size: 0.9rem;
    line-height: 1.6;
    color: var(--text-secondary);
  }
}

// Card Sizes
.card-large {
  display: flex;
  flex-direction: column;
  grid-column: span 2;
  grid-row: span 2;
}

.card-tall {
  grid-column: span 1;
  grid-row: span 2;
}

.card-medium {
  grid-column: span 1;
  grid-row: span 1;
}

.card-small {
  grid-column: span 1;
  grid-row: span 1;
  padding: 1.25rem;

  .card-icon {
    width: 40px;
    height: 40px;
    margin-bottom: 0.75rem;
  }

  h3 {
    margin-bottom: 0.25rem;
    font-size: 1rem;
  }

  p {
    font-size: 0.8rem;
  }
}

.card-wide {
  display: flex;
  align-items: center;
  grid-column: span 2;
  grid-row: span 1;
  gap: 2rem;

  .card-content {
    flex: 1;
  }
}

// Editor Card Visual
.card-editor {
  background: linear-gradient(135deg, var(--surface-base), var(--surface-raised));

  .card-visual {
    display: flex;
    flex: 1;
    align-items: flex-end;
  }

  .editor-preview {
    width: 100%;
    padding: 1rem;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 13px;
    line-height: 1.8;
    background: var(--surface-base);
  }

  .editor-line {
    white-space: nowrap;
    overflow: hidden;
  }

  .syntax-heading {
    font-weight: 700;
    color: var(--primary);
  }

  .syntax-text {
    color: var(--text-body);
  }

  .syntax-bold {
    font-weight: 700;
    color: var(--purple);
  }

  .syntax-code {
    padding: 2px 6px;
    border-radius: var(--radius-xs);
    color: var(--green);
    background: var(--green-bg);
  }

  .syntax-link {
    color: var(--blue);
    text-decoration: underline;
  }

  .syntax-list {
    color: var(--orange);
  }

  .cursor {
    display: inline-block;
    width: 2px;
    height: 16px;
    vertical-align: text-bottom;
    background: var(--primary);
    margin-inline-start: 2px;
  }
}

// Organization Card Visual
.card-organize {
  .card-visual {
    margin-top: auto;
    padding-top: 1rem;
  }

  .folder-tree {
    font-size: 13px;
  }

  .folder-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    border-radius: var(--radius-md);
    transition: background 0.2s;

    &:hover {
      background: var(--surface-raised);
    }

    &.nested {
      margin-inline-start: 1.25rem;
    }

    &.nested-2 {
      margin-inline-start: 2.5rem;
    }
  }

  .folder-icon {
    font-size: 16px;
  }
}

// Collab Card Visual
.card-collab {
  .card-visual {
    margin-top: auto;
    padding-top: 1rem;
  }

  .collab-avatars {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .avatar-stack {
    display: flex;

    img {
      width: 32px;
      height: 32px;
      border: 2px solid var(--surface-base);
      border-radius: 50%;
      margin-inline-start: -8px;

      &:first-child {
        margin-inline-start: 0;
      }
    }

    .avatar-more {
      display: flex;
      justify-content: center;
      align-items: center;
      width: 32px;
      height: 32px;
      border: 2px solid var(--surface-base);
      border-radius: 50%;
      font-size: 11px;
      font-weight: 600;
      color: white;
      background: var(--primary);
      margin-inline-start: -8px;
    }
  }

  .editing-text {
    font-size: 12px;
    color: var(--text-secondary);
  }
}

// Search Card Visual
.card-search {
  .card-visual {
    flex: 1.2;
  }

  .search-demo {
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface-raised);
    overflow: hidden;
  }

  .search-input {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 14px;
    border-bottom: 1px solid var(--border);
    font-size: 14px;
    color: var(--text-secondary);

    .kbd {
      padding: 4px 8px;
      border: 1px solid var(--border);
      border-radius: var(--radius-sm);
      font-size: 11px;
      font-weight: 600;
      background: var(--surface-base);
      margin-inline-start: auto;
    }
  }

  .search-results {
    padding: 8px;
  }

  .search-result {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    cursor: pointer;
    transition: background 0.2s;

    &:hover {
      background: var(--surface-base);
    }

    .result-icon {
      font-size: 20px;
    }

    .result-content {
      display: flex;
      flex-direction: column;
    }

    .result-title {
      font-size: 13px;
      font-weight: 600;
    }

    .result-path {
      font-size: 11px;
      color: var(--text-secondary);
    }
  }
}

// Publish Card Visual
.card-publish {
  .card-visual {
    margin-top: auto;
    padding-top: 1rem;
  }

  .publish-preview {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 14px;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    font-size: 13px;
    background: var(--surface-raised);
  }

  .url-bar {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--text-secondary);
  }

  .status-badge {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 10px;
    border-radius: 100px;
    font-size: 11px;
    font-weight: 600;

    &.published {
      color: var(--green);
      background: var(--green-bg);

      .dot {
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background: var(--green);
      }
    }
  }
}

// Themes Card
.card-themes {
  background: linear-gradient(135deg, var(--surface-raised), var(--surface-base));

  .card-icon {
    color: var(--purple);
    background: var(--purple-bg);
  }
}

// CDN Card
.card-cdn {
  background: linear-gradient(135deg, var(--surface-raised), var(--surface-base));

  .card-icon {
    color: var(--purple);
    background: var(--purple-bg);
  }
}

// Responsive
@media screen and (width <= 1200px) {
  .bento-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .card-large {
    flex-direction: row;
    align-items: center;
    grid-column: span 2;
    grid-row: span 1;
    gap: 2rem;
  }

  .card-tall {
    grid-column: span 1;
    grid-row: span 1;
  }

  .card-wide {
    grid-column: span 2;
  }
}

@media screen and (width <= 768px) {
  .bento-section {
    padding: 4rem 1rem;
  }

  .bento-grid {
    grid-template-columns: 1fr;
  }

  .card-large,
  .card-wide {
    flex-direction: column;
    align-items: stretch;
    grid-column: span 1;
  }
}
</style>
