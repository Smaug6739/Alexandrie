export default {
  actions: {
    cancel: 'إلغاء',
    extractFrontMatter: 'استخراج Front matter كبيانات وصفية',
    importAll: 'استيراد الكل',
    importing: 'جارٍ الاستيراد...',
    normalizeLineEndings: 'توحيد نهايات الأسطر',
    optionsTitle: 'خيارات الاستيراد',
    preserveTimestamps: 'الإبقاء على الطوابع الزمنية الأصلية',
    skipExisting: 'تخطي المستندات الموجودة (استيراد الجديدة فقط)',
  },

  categories: {
    backup: {
      description: 'استعادة نسخة احتياطية كاملة من Alexandrie تتضمن المستندات والإعدادات.',
      title: 'الاستيراد من نسخة احتياطية',
    },
    files: {
      description: 'استيراد المستندات من ملفات Markdown بخيارات مرنة.',
      title: 'الاستيراد من ملفات',
    },
    folder: {
      description: 'استيراد مجلد كامل (بما في ذلك المجلدات الفرعية والملفات المرفوعة) بخيارات مخصصة للتحكم الكامل.',
      title: 'استيراد مجلد',
    },
  },

  files: {
    importable:
      'يمكنك استيراد ملفات Markdown أو مجلد يحتوي على ملفات Markdown. تُستورد المجلدات مع جميع مجلداتها الفرعية، وتُحفظ بنيتها إذا اخترت خيار استيراد الكل.',
    meta: {
      description: 'استيراد ملفات Markdown بسرعة مع خيارات للوجهة والمعالجة.',
      title: 'الاستيراد من ملفات Markdown',
    },
    toImport: 'العناصر المراد استيرادها',
  },

  folder: {
    defaultColor: 'اللون الافتراضي للمستندات المستوردة',
    defaultDescription: 'الوصف الافتراضي للمستندات المستوردة',
    defaultIcon: 'الأيقونة الافتراضية للمستندات المستوردة (SVG أو إيموجي Unicode)',
    defaultParent: 'الفئة الأصل الافتراضية للمستندات المستوردة',
    defaultTags: 'الوسوم الافتراضية للمستندات المستوردة (مفصولة بفواصل)',
    defaultTheme: 'السمة الافتراضية للمستندات المستوردة',
    defaultThumbnail: 'الصورة المصغّرة الافتراضية للمستندات المستوردة (SVG أو إيموجي Unicode)',
    options: 'خيارات الاستيراد المتقدمة',
  },

  header: {
    changeFile: 'تغيير الملف',
    created: 'تاريخ الإنشاء',
    documents: 'المستندات',
    files: 'الملفات',
    metadata: 'البيانات الوصفية',
    settings: 'الإعدادات',
    title: 'معلومات النسخة الاحتياطية',
    totalDocuments: 'إجمالي المستندات',
    totalSize: 'الحجم الإجمالي',
    version: 'الإصدار',
  },

  meta: {
    breadcrumb: 'عمليات الاستيراد',
    description: 'يمكنك استيراد المستندات من تصدير سابق. وإن لم يكن لديك تصدير، فأنشئه من',
    settingsLink: 'الإعدادات',
    title: 'استيراد المستندات',
  },

  notifications: {
    importCompleteMessage: 'تم استيراد المستندات.',
    importCompleteTitle: 'اكتمل الاستيراد',
    importFailedMessage: 'حدث خطأ أثناء الاستيراد. يرجى المحاولة مرة أخرى.',
    importFailedTitle: 'تعذّر الاستيراد',
    localImportedMessage: 'تم استبدال إعداداتك المحلية بالنسخة الاحتياطية.',
    localImportedTitle: 'تم استيراد الإعدادات المحلية',
  },

  progress: {
    title: 'تقدم الاستيراد',
  },

  report: {
    empty: 'لا توجد عناصر مستوردة لعرضها.',
    startNew: 'بدء استيراد جديد',
    title: 'تقرير الاستيراد',
  },

  steps: {
    select: {
      analyzing: 'جارٍ التحليل...',
      startImport: 'بدء الاستيراد',
    },
  },

  summary: {
    documentsToUpdate: 'المستندات المراد تحديثها',
    newDocuments: 'المستندات الجديدة',
    title: 'ملخص الاستيراد',
    unchanged: 'دون تغيير',
  },

  tabs: {
    backup: 'النسخة الاحتياطية',
    current: 'الحالي',
    import: 'استيراد',
    importFromBackup: 'الاستيراد من نسخة احتياطية',
    importLocalSettings: 'استيراد الإعدادات المحلية',
    importSelected: 'استيراد المحدد ({count})',
    localSettings: 'الإعدادات والتفضيلات المحلية',
    localSettingsAvailable: 'يمكن استيراد الإعدادات والتفضيلات المحلية',
    localSettingsWarning: 'سيؤدي هذا إلى استبدال إعداداتك المحلية الحالية، بما فيها المقتطفات',
    newDocuments: 'المستندات الجديدة',
    noLocalSettings: 'لم يُعثر على إعدادات محلية في النسخة الاحتياطية',
    noNewDocuments: 'لا توجد مستندات جديدة للاستيراد',
    noUpdates: 'لا توجد مستندات للتحديث',
    replaceLocalSettings: 'هل تريد استبدال إعداداتك المحلية بالنسخة الاحتياطية؟',
    selectAll: 'تحديد الكل',
    updates: 'التحديثات',
    updateSelected: 'تحديث المحدد ({count})',
  },
};
