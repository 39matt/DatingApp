import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { CookieService } from 'ngx-cookie-service';

export const authGuard = () => {
  const cookies = inject(CookieService);
  const router = inject(Router);

  const username = cookies.get('username');

  if (username) {
    return true;
  }

  router.navigate(['/login']);
  return false;
};
