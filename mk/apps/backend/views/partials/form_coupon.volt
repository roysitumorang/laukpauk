{{ flashSession.output() }}
{{ tag.form(['action': action]) }}
	<div class="mb-3">
		<label class="form-label fw-semibold">Kode Kupon</label>
		{{ tag.inputText('code', coupon.code, ['disabled': coupon.id ? true : null, 'maxlength': 15, 'class': 'form-control form-40', 'placeholder': 'Kode Kupon']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Diskon</label>
		{{ tag.inputText('price_discount', coupon.priceDiscount, ['class': 'form-control form-30', 'placeholder': 'Diskon']) }}
		{{ tag.selectField('discount_type', discountTypes, coupon.discountType, ['class': 'form-select form-20']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tanggal Berlaku</label>
		{{ tag.inputDate('effective_date', coupon.effectiveDate, ['class': 'form-control form-30']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tanggal Expired</label>
		{{ tag.inputDate('expiry_date', coupon.expiryDate, ['class': 'form-control form-30']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Minimum Pembelian (Rp)</label>
		{{ tag.inputText('minimum_purchase', coupon.minimumPurchase, ['maxlength': 10, 'placeholder': '0', 'class': 'form-control form-30']) }}<br>
		Catatan: Nilai kupon akan dihitung dari nilai total belanja
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Status</label>
		{{ tag.selectField('status', couponStatus, coupon.status, ['class': 'form-select form-30']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Cara Penggunaan</label>
		{{ tag.selectField('multiple_use', usageTypes, coupon.multipleUse, ['class': 'form-select form-30']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Pemakaian maksimal</label>
		{{ tag.inputText('maximum_usage', coupon.maximumUsage, ['maxlength': 15, 'class': 'form-control form-30', 'placeholder': 'Pemakaian maksimal']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Berlaku untuk versi minimal</label>
		{{ tag.selectField('release_id', releases, coupon.releaseId, ['class': 'form-select'], ['id', 'version'], '- semua versi -') }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Deskripsi</label>
		{{ tag.inputTextarea('description', coupon.description, ['placeholder': 'Deskripsi Kupon', 'rows': 5, 'class': 'form-control form-50']) }}
	</div>
	<div class="mb-3">
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</div>
{{ tag.close('form') }}
