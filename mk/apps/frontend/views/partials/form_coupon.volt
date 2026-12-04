{{ flashSession.output() }}
<form method="POST" action="{{ action }}">
	<div class="mb-3">
		<label class="form-label fw-semibold">Kode Kupon</label>
		<input type="text" name="code" value="{{ coupon.code }}"{% if coupon.id %} disabled{% endif %} maxlength="15" class="form-control form-40" placeholder="Kode Kupon">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Diskon</label>
		<input type="text" name="price_discount" value="{{ coupon.priceDiscount }}" class="form-control form-30">
		<select name="discount_type" class="form-select form-20">
		{% for key, value in discountTypes %}
			<option value="{{ key }}"{% if coupon.discountType == key %} selected{% endif %}>{{ value }}</option>
		{% endfor %}
		</select>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tanggal Berlaku</label>
		<input type="date" name="effective_date" value="{{ coupon.effectiveDate }}" class="form-control form-30">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tanggal Expired</label>
		<input type="date" name="expiry_date" value="{{ coupon.expiryDate }}" class="form-control form-30">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Minimum Pembelian (Rp)</label>
		<input type="text" name="minimum_purchase" value="{{ coupon.minimumPurchase }}" maxlength="10" placeholder="0" class="form-control form-30"><br>
		Catatan: Nilai kupon akan dihitung dari nilai total belanja
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Status</label>
		<select name="status" class="form-select form-30">
		{% for key, value in status %}
			<option value="{{ key }}"{% if coupon.status == key %} selected{% endif %}>{{ value }}</option>
		{% endfor %}
		</select>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Cara Penggunaan</label>
		<select name="multiple_use" class="form-select form-30">
		{% for key, value in usageTypes %}
			<option value="{{ key }}"{% if coupon.multipleUse == key %} selected{% endif %}>{{ value }}</option>
		{% endfor %}
		</select>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Deskripsi</label>
		<textarea name="description" placeholder="Deskripsi Kupon" rows="5" class="form-control form-50">{{ coupon.description }}</textarea>
	</div>
	<div class="mb-3">
		<button type="submit" class="btn btn-primary">SIMPAN</button>
	</div>
</form>
