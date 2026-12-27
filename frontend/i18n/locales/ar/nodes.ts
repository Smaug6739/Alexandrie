export default {
  actions: {
    copyPublicLink: 'نسخ الرابط العام',
    editMeta: 'تعديل البيانات الوصفية',
    exportAsMarkdown: 'تصدير بتنسيق Markdown',
    managePermissions: 'إدارة الصلاحيات',
    newDocument: '+ إنشاء مستند جديد',
    publicLink: 'الرابط العام',
    removeFromShared: 'إزالة من العناصر المشارَكة',
    resetBoard: 'إعادة تعيين اللوحة',
    share: 'مشاركة',
  },
  category: {
    editTitle: 'الفئة ومساحة العمل',
    iconHint: 'يدعم SVG',
    name: 'الفئات | الفئة | الفئتان | الفئات | الفئات | الفئات',
    new: 'فئة جديدة',
    notifications: {
      created: 'تم إنشاء الفئة',
      creationError: 'تعذّر إنشاء الفئة',
      updated: 'تم تحديث الفئة',
    },
    orderHint: 'ترتيب الفئة في الشريط الجانبي',
    uncategorized: 'بلا فئة',
  },

  container: {
    createNewDocument: '+ إنشاء مستند جديد',
    import: 'استيراد',
    newCategory: '+ فئة',
    newWorkspace: '+ مساحة عمل',
    noDocuments: 'لم يُعثر على مستندات',
    noDocumentsDescription: 'لا توجد مستندات في هذه الفئة',
    noWorkspaces: 'لم يُعثر على مساحة عمل أو فئة',
    searchPlaceholder: 'بحث عن مساحة عمل...',
    title: 'مساحات العمل والفئات',
  },

  document: {
    childs: 'المستندات الفرعية',
    editPage: 'تعديل الصفحة',
    lastUpdated: 'آخر تحديث',
    nextPage: 'الصفحة التالية',
    prevPage: 'الصفحة السابقة',
    TOC: 'جدول المحتويات',
  },

  filter: {
    footer: 'التطابقات: {count} / {total}',
    title: 'تصفية العناصر',
    toClose: 'للإغلاق',
  },

  modals: {
    delete: {
      bulkCount:
        'لا توجد عناصر للحذف. | سيؤدي هذا الإجراء إلى حذف عنصر واحد. | سيؤدي هذا الإجراء إلى حذف عنصرين. | سيؤدي هذا الإجراء إلى حذف {count} عناصر. | سيؤدي هذا الإجراء إلى حذف {count} عنصرًا. | سيؤدي هذا الإجراء إلى حذف {count} عنصر.',
      confirm: 'هل تريد حذف هذا العنصر ({type})؟',
      confirmBulk: 'هل تريد حذف العناصر المحددة؟',
      hasChildren:
        'لا توجد مستندات فرعية ضمن هذا العنصر ({type}). | يحتوي هذا العنصر ({type}) على مستند فرعي واحد. سيُحذف أيضًا. | يحتوي هذا العنصر ({type}) على مستندين فرعيين. سيُحذفان أيضًا. | يحتوي هذا العنصر ({type}) على {count} مستندات فرعية. ستُحذف أيضًا. | يحتوي هذا العنصر ({type}) على {count} مستندًا فرعيًا. ستُحذف أيضًا. | يحتوي هذا العنصر ({type}) على {count} مستند فرعي. ستُحذف أيضًا.',
      irreversible: 'لا يمكن التراجع عن هذا الإجراء',
      title: 'حذف العنصر ({type})',
      titleBulk: 'حذف العناصر',
    },
    join: {
      access: 'الوصول إلى العنصر',
      helperText: 'يلزم إدخال رمز دعوة أو رابط دعوة قبل المتابعة.',
      inputPlaceholder: 'ABC123 أو https://.../join-workspace?code=ABC123',
      join: 'انضمام',
      joining: 'جارٍ الانضمام...',
      label: 'رمز الدعوة أو رابطها',
      subtitle:
        'ألصق رمز دعوة أو رابط دعوة كاملًا. إذا كنت قد انضممت بالفعل إلى مساحة العمل هذه بمستوى صلاحية مختلف، فسيُحتفظ بأعلى مستوى فقط.',
      title: 'الانضمام إلى فريق أو مساحة عمل',
    },
    metadata: {
      emojiOrIcon: 'إيموجي أو أيقونة',
      emojiOrIconHint: 'يدعم SVG والإيموجي',
      labelAppearance: 'المظهر',
      labelMedia: 'الوسائط',
      labelOrganization: 'التنظيم',
      pinDescription: 'تثبيت هذا المستند في أعلى مساحة عملك',
      thumbnail: 'الصورة المصغّرة',
      thumbnailHint: 'يدعم SVG',
      title: 'البيانات الوصفية',
    },
    permissions: {
      addPermission: 'إضافة',
      defaultPermission: 'الصلاحية الافتراضية للمستخدمين الجدد',
      generalAccess: 'الوصول العام',
      inviteCreate: 'إنشاء دعوة',
      inviteCreateProgress: 'جارٍ إنشاء الدعوة...',
      inviteEmpty: 'لا توجد دعوات بعد',
      inviteLabel: 'دعوات العنصر',
      invitePermission: 'الصلاحية',
      managePermissions: 'إدارة الصلاحيات',
      noPermissions: 'لم تُحدَّد أي صلاحية',
      noResults: 'لم يُعثر على نتائج',
      publicInfo: 'سيكون هذا المستند متاحًا للجميع عبر عنوان URL فريد.',
      removePermission: 'إزالة الصلاحية',
      searchPlaceholder: 'اسم المستخدم أو البريد الإلكتروني',
      searchUser: 'بحث عن مستخدم',
      shareLink: 'شارك هذا الرابط ليتمكن أي شخص من عرض المستند دون حساب:',
      title: 'إدارة الصلاحيات',
    },
    removeShared: {
      childWarning:
        'لا توجد مستندات فرعية ضمن هذا المستند. | يحتوي هذا المستند على مستند فرعي واحد. سيُزال أيضًا. | يحتوي هذا المستند على مستندين فرعيين. سيُزالان أيضًا. | يحتوي هذا المستند على {count} مستندات فرعية. ستُزال أيضًا. | يحتوي هذا المستند على {count} مستندًا فرعيًا. ستُزال أيضًا. | يحتوي هذا المستند على {count} مستند فرعي. ستُزال أيضًا.',
      confirm: 'هل تريد إزالة هذا المستند؟',
      noAccess: 'بعد هذا الإجراء لن تتمكن من الوصول إلى هذا المستند.',
      success: 'تمت إزالة المستند',
      title: 'إزالة هذا المستند',
    },
  },

  nodes: 'العناصر',

  notifications: {
    linkCopied: 'تم نسخ الرابط إلى الحافظة',
  },

  // From the shared_target api (PWA)
  share: {
    actionChoose: 'ماذا تريد أن تفعل؟',
    actionCreateDocument: 'إنشاء مستند جديد',
    actionCreateDocumentDesc: 'إنشاء مستند Markdown جديد بالمحتوى المشارَك',
    actionUploadResource: 'رفع كمورد',
    actionUploadResourceDesc: 'رفع المحتوى المشارَك كمورد (صورة أو ملف PDF أو غير ذلك) والحصول على رابط لإدراجه في مستنداتك',
    chooseDestination: 'اختر مكان حفظ هذا المحتوى.',
    description: 'محتوى وارد من تطبيق آخر.',
    sharedContent: 'المحتوى المشارَك',
    title: 'مشاركة المحتوى',
  },

  tags: 'الوسوم',

  types: {
    category: 'الفئات | الفئة | الفئتان | الفئات | الفئات | الفئات',
    document: 'المستندات | المستند | المستندان | المستندات | المستندات | المستندات',
    resource: 'مورد',
    workspace: 'مساحة عمل',
  },

  workspace: {
    all: 'جميع مساحات العمل',
    new: 'مساحة عمل جديدة',
    shared: 'تمت مشاركته معي',
  },
};
