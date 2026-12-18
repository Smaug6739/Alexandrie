export default {
  actions: {
    cancel: 'Avbryt',
    extractFrontMatter: 'Extrahera frontmatter som metadata',
    importAll: 'Importera alla',
    importing: 'Importerar...',
    normalizeLineEndings: 'Normalisera radslut',
    optionsTitle: 'Importalternativ',
    preserveTimestamps: 'Bevara ursprungliga tidsstämplar',
    skipExisting: 'Hoppa över befintliga dokument (importera bara nya)',
  },

  categories: {
    backup: {
      description: 'Återställ en fullständig säkerhetskopia för Alexandrie med dokument och inställningar.',
      title: 'Importera från säkerhetskopia',
    },
    files: {
      description: 'Importera dokument från Markdown-filer med flexibla alternativ.',
      title: 'Importera från filer',
    },
    folder: {
      description: 'Importera en hel mapp (inklusive undermappar och uppladdningar) med egna alternativ för full kontroll.',
      title: 'Importera mapp',
    },
  },

  files: {
    importable:
      'Du kan importera Markdown-filer eller en mapp som innehåller Markdown-filer. Mappar importeras rekursivt med bibehållen struktur om du väljer alternativet Importera alla.',
    meta: {
      description: 'Importera Markdown-filer snabbt med alternativ för målplats och bearbetning.',
      title: 'Importera från Markdown-filer',
    },
    toImport: 'Objekt att importera',
  },

  folder: {
    defaultColor: 'Standardfärg för importerade dokument',
    defaultDescription: 'Standardbeskrivning för importerade dokument',
    defaultIcon: 'Standardikon för importerade dokument (SVG eller Unicode-emoji)',
    defaultParent: 'Överordnad standardkategori för importerade dokument',
    defaultTags: 'Standardtaggar för importerade dokument (kommaseparerade)',
    defaultTheme: 'Standardtema för importerade dokument',
    defaultThumbnail: 'Standardminiatyrbild för importerade dokument (SVG eller Unicode-emoji)',
    options: 'Avancerade importalternativ',
  },

  header: {
    changeFile: 'Byt fil',
    created: 'Skapad',
    documents: 'Dokument',
    files: 'Filer',
    metadata: 'Metadata',
    settings: 'Inställningar',
    title: 'Information om säkerhetskopia',
    totalDocuments: 'Totalt antal dokument',
    totalSize: 'Total storlek',
    version: 'Version',
  },

  meta: {
    breadcrumb: 'Importer',
    description: 'Du kan importera dokument från en tidigare export. Om du inte har någon kan du skapa en i',
    settingsLink: 'inställningarna',
    title: 'Importera dokument',
  },

  notifications: {
    importCompleteMessage: 'Dokumenten har importerats.',
    importCompleteTitle: 'Import slutförd',
    importFailedMessage: 'Ett fel uppstod vid importen. Försök igen.',
    importFailedTitle: 'Import misslyckades',
    localImportedMessage: 'Dina lokala inställningar har ersatts med säkerhetskopian.',
    localImportedTitle: 'Lokala inställningar importerade',
  },

  progress: {
    title: 'Importförlopp',
  },

  report: {
    empty: 'Det finns inga importerade objekt att visa.',
    startNew: 'Starta en ny import',
    title: 'Importrapport',
  },

  steps: {
    select: {
      analyzing: 'Analyserar...',
      startImport: 'Starta import',
    },
  },

  summary: {
    documentsToUpdate: 'Dokument att uppdatera',
    newDocuments: 'Nya dokument',
    title: 'Importsammanfattning',
    unchanged: 'Oförändrat',
  },

  tabs: {
    backup: 'Säkerhetskopia',
    current: 'Nuvarande',
    import: 'Importera',
    importFromBackup: 'Importera från säkerhetskopia',
    importLocalSettings: 'Importera lokala inställningar',
    importSelected: 'Importera urval ({count})',
    localSettings: 'Lokala inställningar och preferenser',
    localSettingsAvailable: 'Lokala inställningar och preferenser kan importeras',
    localSettingsWarning: 'Detta skriver över dina nuvarande lokala inställningar, inklusive textsnuttar',
    newDocuments: 'Nya dokument',
    noLocalSettings: 'Inga lokala inställningar hittades i säkerhetskopian',
    noNewDocuments: 'Inga nya dokument att importera',
    noUpdates: 'Inga dokument att uppdatera',
    replaceLocalSettings: 'Vill du ersätta dina lokala inställningar med säkerhetskopian?',
    selectAll: 'Markera alla',
    updates: 'Uppdateringar',
    updateSelected: 'Uppdatera urval ({count})',
  },
};
