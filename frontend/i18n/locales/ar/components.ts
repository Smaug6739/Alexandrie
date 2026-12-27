export default {
  commandCenter: {
    advanced: {
      allCategories: 'جميع الفئات',
      category: 'الفئة',
      clear: 'مسح',
      created: 'تاريخ الإنشاء',
      dateRange: 'النطاق الزمني',
      from: 'من',
      modified: 'تاريخ التعديل',
      searchInContent: 'البحث في المحتوى',
      searchInContentHint: 'البحث داخل نص المستند (يلزم إدخال كلمة كاملة)',
      tags: 'الوسوم',
      title: 'عوامل التصفية المتقدمة',
      to: 'إلى',
    },
    beta: 'تجريبي',
    close: 'إغلاق',
    navigate: 'التنقل',
    noResults: 'لا توجد نتائج لـ «{query}»',
    searchPlaceholder: 'ابحث عن صفحة أو إجراء أو مستند...',
    sections: {
      documents: 'المستندات',
      pagesAndActions: 'الصفحات والإجراءات',
    },
    select: 'تحديد',
    switchTabs: 'التبديل بين علامات التبويب',
    tabs: {
      advanced: 'متقدم',
      quick: 'سريع',
    },
  },

  dataTable: {
    rowsPerPage: 'عدد الصفوف في الصفحة',
    searchPlaceholder: 'بحث...',
    showing: 'عرض {start} إلى {end} من أصل {total} من الإدخالات',
  },

  editor: {
    placeholder: {
      description: 'وصف المستند',
      title: 'عنوان المستند',
    },
    title: 'محرر Markdown',
  },

  filter: {
    all: 'الكل',
    ascending: 'تصاعدي',
    assigned: 'مُسنَد',
    contains: 'يحتوي على',
    created: 'تاريخ الإنشاء',
    descending: 'تنازلي',
    exact: 'تطابق تام',
    match: 'نوع المطابقة',
    modified: 'تاريخ التعديل',
    sort: 'الفرز حسب',
    startsWith: 'يبدأ بـ',
    status: 'الحالة',
    tags: 'الوسوم',
    unassigned: 'غير مُسنَد',
  },

  kanban: {
    addColumn: 'إضافة عمود',
    addDocument: 'إضافة مستند',
    changeColor: 'تغيير اللون',
    deleteColumn: 'حذف العمود',
    deleteColumnModal: {
      confirm: 'هل تريد حذف العمود «{title}»؟',
      emptyColumn: 'هذا العمود فارغ.',
      hasDocuments:
        'لا توجد مستندات في هذا العمود. | يحتوي هذا العمود على مستند واحد. سيُنقل إلى العمود الأول. | يحتوي هذا العمود على مستندين. سيُنقلان إلى العمود الأول. | يحتوي هذا العمود على {count} مستندات. ستُنقل إلى العمود الأول. | يحتوي هذا العمود على {count} مستندًا. ستُنقل إلى العمود الأول. | يحتوي هذا العمود على {count} مستند. ستُنقل إلى العمود الأول.',
      title: 'حذف العمود',
    },
    dragHere: 'اسحب المستندات إلى هنا',
    editName: 'تعديل الاسم',
    manageAssignees: 'إدارة المسنَد إليهم',
    noAssignees: 'لم يُسنَد إلى أي مستخدم',
    noDocuments: 'لا توجد مستندات',
    resetBoard: {
      confirm: 'هل تريد إعادة تعيين لوحة Kanban؟',
      reset: 'إعادة التعيين',
      title: 'إعادة تعيين لوحة Kanban',
      warning: 'لا يمكن التراجع عن هذا الإجراء. ستُحذف جميع الأعمدة وتُنقل البطاقات إلى العمود الأول.',
    },
    searchHint: 'أدخل 3 أحرف على الأقل للبحث.',
    usersAssigned: 'المستخدمون المسنَد إليهم',
  },

  navbar: {
    commandCenter: 'لوحة الأوامر (Ctrl+K)',
    searchHint: 'اضغط {key} للتنقل',
  },

  noContent: {
    nothingHere: 'لا يوجد ما يمكن عرضه هنا',
  },

  sessionCard: {
    current: 'الحالية',
    inactive: 'غير نشطة',
    lastActivity: 'آخر نشاط',
    loggedOut: 'وقت تسجيل الخروج',
    login: 'وقت تسجيل الدخول',
    unknownIP: 'عنوان IP غير معروف',
    unknownLocation: 'موقع غير معروف',
    userAgent: 'وكيل المستخدم (User agent)',
  },

  sidebar: {
    allWorkspaces: 'جميع مساحات العمل',
    closeAll: 'إغلاق الكل',
    editWorkspace: 'تعديل مساحة العمل',
    joinWorkspace: 'الانضمام إلى مساحة عمل',
    nav: {
      cdn: 'CDN',
      documents: 'المستندات',
      home: 'الرئيسية',
      imports: 'عمليات الاستيراد',
      manageCategories: 'إدارة الفئات',
      newPage: 'صفحة جديدة',
      settings: 'الإعدادات',
      teams: 'الفرق',
    },
    newCategory: 'فئة جديدة',
    newDoc: 'مستند جديد',
    newWorkspace: 'مساحة عمل جديدة',
    noWorkspaces: 'لم يُعثر على مساحات عمل',
    openAll: 'فتح الكل',
    searchPlaceholder: 'بحث أو Ctrl + K',
    sharedWithMe: 'تمت مشاركته معي',
    toggleDock: 'إظهار شريط التطبيقات أو إخفاؤه',
    workspaces: 'مساحات العمل',
  },

  tagInput: {
    placeholder: 'اضغط Enter لإضافة وسم',
  },

  viewSelection: {
    kanban: 'Kanban',
    list: 'قائمة',
    table: 'جدول',
  },
};
