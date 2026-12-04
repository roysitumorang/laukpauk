{{ flashSession.output() }}
<form method="POST" action="{{ action }}">
	<table class="table table-striped">
		<tr>
			<td>
				<b>Kode Kupon :</b><br>
				<input type="text" name="code" value="{{ coupon.code }}"{% if coupon.id %} disabled{% endif %} size="15" maxlength="15" class="form-control form-40" placeholder="Kode Kupon">
			</td>
		</tr>
		<tr>
			<td>
				<b>Diskon :</b><br>
				<input type="text" name="price_discount" value="{{ coupon.priceDiscount }}" size="40" class="form-control form-30">
				<select name="discount_type" class="form-control form-20">
				{% for key, value in discountTypes %}
					<option value="{{ key }}"{% if coupon.discountType == key %} selected{% endif %}>{{ value }}</option>
				{% endfor %}
				</select>
			</td>
		</tr>
		<tr>
			<td>
				<b>Tanggal Berlaku :</b><br>
				<input type="date" name="effective_date" value="{{ coupon.effectiveDate }}" class="form-control form-30">
			</td>
		</tr>
		<tr>
			<td>
				<b>Tanggal Expired :</b><br>
				<input type="date" name="expiry_date" value="{{ coupon.expiryDate }}" class="form-control form-30">
			</td>
		</tr>
		<tr>
			<td>
				<b>Minimum Pembelian (Rp) :</b><br>
				<input type="text" name="minimum_purchase" value="{{ coupon.minimumPurchase }}" size="10" maxlength="10" placeholder="0" class="form-control form-30"><br>
				Catatan: Nilai kupon akan dihitung dari nilai total belanja
			</td>
		</tr>
		<tr>
			<td>
				<b>Status :</b><br>
				<select name="status" class="form-control form-30">
				{% for key, value in status %}
					<option value="{{ key }}"{% if coupon.status == key %} selected{% endif %}>{{ value }}</option>
				{% endfor %}
				</select>
			</td>
		</tr>
		<tr>
			<td>
				<b>Cara Penggunaan :</b><br>
				<select name="multiple_use" class="form-control form-30">
				{% for key, value in usageTypes %}
					<option value="{{ key }}"{% if coupon.multipleUse == key %} selected{% endif %}>{{ value }}</option>
				{% endfor %}
				</select>
			</td>
		</tr>
		<tr>
			<td>
				<b>Deskripsi :</b><br>
				<textarea name="description" placeholder="Deskripsi Kupon" cols="50" rows="5" class="form-control form-50">{{ coupon.description }}</textarea>
			</td>
		</tr>
		<tr>
			<td>
				<button type="submit" class="btn btn-info">SIMPAN</button>
			</td>
		</tr>
	</table>
</form>
