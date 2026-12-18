export default {
  actions: {
    copyPublicLink: 'Kopiera offentlig länk',
    editMeta: 'Redigera metadata',
    exportAsMarkdown: 'Exportera som Markdown',
    managePermissions: 'Hantera behörigheter',
    newDocument: '+ Skapa nytt dokument',
    publicLink: 'Offentlig länk',
    removeFromShared: 'Ta bort från delade',
    resetBoard: 'Återställ tavla',
    share: 'Dela',
  },
  category: {
    editTitle: 'Kategori och arbetsyta',
    iconHint: 'Stöd för SVG',
    name: 'Kategori | Kategorier',
    new: 'Ny kategori',
    notifications: {
      created: 'Kategorin skapades',
      creationError: 'Det gick inte att skapa kategorin',
      updated: 'Kategorin uppdaterades',
    },
    orderHint: 'Kategorins ordning i sidopanelen',
    uncategorized: 'Okategoriserat',
  },

  container: {
    createNewDocument: '+ Skapa nytt dokument',
    import: 'Importera',
    newCategory: '+ Kategori',
    newWorkspace: '+ Arbetsyta',
    noDocuments: 'Inga dokument hittades',
    noDocumentsDescription: 'Det finns inga dokument i den här kategorin',
    noWorkspaces: 'Ingen arbetsyta eller kategori hittades',
    searchPlaceholder: 'Sök efter en arbetsyta...',
    title: 'Arbetsytor och kategorier',
  },

  document: {
    childs: 'Underdokument',
    editPage: 'Redigera sida',
    lastUpdated: 'Senast uppdaterad',
    nextPage: 'Nästa sida',
    prevPage: 'Föregående sida',
    TOC: 'Innehållsförteckning',
  },

  filter: {
    footer: 'Träffar: {count} / {total}',
    title: 'Filtrera noder',
    toClose: 'för att stänga',
  },

  modals: {
    delete: {
      bulkCount: 'Den här åtgärden tar bort {count} noder.',
      confirm: 'Vill du ta bort det här objektet ({type})?',
      confirmBulk: 'Vill du ta bort de markerade noderna?',
      hasChildren: 'Det här objektet ({type}) har {count} underdokument som också kommer att tas bort.',
      irreversible: 'Den här åtgärden går inte att ångra',
      title: 'Ta bort {type}',
      titleBulk: 'Ta bort noder',
    },
    join: {
      access: 'Nodåtkomst',
      helperText: 'En inbjudningskod eller länk krävs för att fortsätta.',
      inputPlaceholder: 'ABC123 eller https://.../join-workspace?code=ABC123',
      join: 'Gå med',
      joining: 'Ansluter...',
      label: 'Inbjudningskod eller länk',
      subtitle:
        'Klistra in en inbjudningskod eller en fullständig inbjudningslänk. Om du redan har gått med i arbetsytan med en annan behörighetsnivå behålls bara den högsta nivån.',
      title: 'Gå med i ett team eller en arbetsyta',
    },
    metadata: {
      emojiOrIcon: 'Emoji eller ikon',
      emojiOrIconHint: 'Stöd för SVG och emojis',
      labelAppearance: 'Utseende',
      labelMedia: 'Media',
      labelOrganization: 'Organisering',
      pinDescription: 'Fäst det här dokumentet överst i din arbetsyta',
      thumbnail: 'Miniatyrbild',
      thumbnailHint: 'Stöd för SVG',
      title: 'Metadata',
    },
    permissions: {
      addPermission: 'Lägg till',
      defaultPermission: 'Standardbehörighet för nya användare',
      generalAccess: 'Allmän åtkomst',
      inviteCreate: 'Skapa inbjudan',
      inviteCreateProgress: 'Skapar inbjudan...',
      inviteEmpty: 'Inga inbjudningar ännu',
      inviteLabel: 'Nodinbjudningar',
      invitePermission: 'Behörighet',
      managePermissions: 'Hantera behörigheter',
      noPermissions: 'Ingen behörighet angiven',
      noResults: 'Inga resultat hittades',
      publicInfo: 'Det här dokumentet blir offentligt tillgängligt via en unik URL.',
      removePermission: 'Ta bort behörighet',
      searchPlaceholder: 'Användarnamn eller e-postadress',
      searchUser: 'Sök efter en användare',
      shareLink: 'Dela den här länken så att vem som helst kan visa dokumentet utan konto:',
      title: 'Hantera behörigheter',
    },
    removeShared: {
      childWarning: 'Det här dokumentet har {count} underdokument som också kommer att tas bort.',
      confirm: 'Vill du ta bort det här dokumentet?',
      noAccess: 'Efter den här åtgärden har du inte längre åtkomst till dokumentet.',
      success: 'Dokument borttaget',
      title: 'Ta bort det här dokumentet',
    },
  },

  nodes: 'Noder',

  notifications: {
    linkCopied: 'Länken kopierades till urklipp',
  },

  // From the shared_target api (PWA)
  share: {
    actionChoose: 'Vad vill du göra?',
    actionCreateDocument: 'Skapa nytt dokument',
    actionCreateDocumentDesc: 'Skapa ett nytt Markdown-dokument med det delade innehållet',
    actionUploadResource: 'Ladda upp som resurs',
    actionUploadResourceDesc: 'Ladda upp det delade innehållet som en resurs (bild, PDF m.m.) och få en länk att infoga i dina dokument',
    chooseDestination: 'Välj var du vill spara innehållet.',
    description: 'Innehåll mottaget från en annan app.',
    sharedContent: 'Delat innehåll',
    title: 'Dela innehåll',
  },

  tags: 'Taggar',

  types: {
    category: 'Kategori | Kategorier',
    document: 'Dokument | Dokument',
    resource: 'Resurs',
    workspace: 'Arbetsyta',
  },

  workspace: {
    all: 'Alla arbetsytor',
    new: 'Ny arbetsyta',
    shared: 'Delat med mig',
  },
};
