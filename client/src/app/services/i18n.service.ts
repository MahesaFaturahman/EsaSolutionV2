import { Injectable } from '@angular/core';
import { TranslateService } from '@ngx-translate/core';

@Injectable({
  providedIn: 'root'
})
export class I18nService {
  constructor(private translate: TranslateService) {
    this.translate.setDefaultLang('id');
    const lang = localStorage.getItem('preferredLanguage') || 'id';
    this.translate.use(lang);
  }

  changeLanguage(lang: string): void {
    this.translate.use(lang);
    localStorage.setItem('preferredLanguage', lang);
  }

  getCurrentLanguage(): string {
    return this.translate.currentLang;
  }
}