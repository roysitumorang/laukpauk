{{ flashSession.output() }}
{{ tag.form(['action': action]) }}
	<table class="table table-striped">
		<tr>
			<td>
				<b>Kode Kupon :</b><br>
				{{ tag.inputText('code', coupon.code, ['disabled': coupon.id ? true : null, 'size': 15, 'maxlength': 15, 'class': 'form-control form-40', 'placeholder': 'Kode Kupon']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Diskon :</b><br>
				{{ tag.inputText('price_discount', coupon.priceDiscount, ['size': 40, 'class': 'form-control form-30', 'placeholder': 'Diskon']) }}
				{{ tag.selectField('discount_type', discountTypes, coupon.discountType, ['class': 'form-control form-20']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Tanggal Berlaku :</b><br>
				{{ tag.inputDate('effective_date', coupon.effectiveDate, ['class': 'form-control form-30']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Tanggal Expired :</b><br>
				{{ tag.inputDate('expiry_date', coupon.expiryDate, ['class': 'form-control form-30']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Minimum Pembelian (Rp) :</b><br>
				{{ tag.inputText('minimum_purchase', coupon.minimumPurchase, ['size': 10, 'maxlength': 10, 'placeholder': '0', 'class': 'form-control form-30']) }}<br>
				Catatan: Nilai kupon akan dihitung dari nilai total belanja
			</td>
		</tr>
		<tr>
			<td>
				<b>Status :</b><br>
				{{ tag.selectField('status', couponStatus, coupon.status, ['class': 'form-control form-30']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Cara Penggunaan :</b><br>
				{{ tag.selectField('multiple_use', usageTypes, coupon.multipleUse, ['class': 'form-control form-30']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Pemakaian maksimal :</b><br>
				{{ tag.inputText('maximum_usage', coupon.maximumUsage, ['size': 15, 'maxlength': 15, 'class': 'form-control form-30', 'placeholder': 'Pemakaian maksimal']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Berlaku untuk versi minimal :</b><br>
				{{ tag.selectField('release_id', releases, coupon.releaseId, [], ['id', 'version'], '- semua versi -') }}
			</td>
		</tr>
		<tr>
			<td>
				<b>Deskripsi :</b><br>
				{{ tag.inputTextarea('description', coupon.description, ['placeholder': 'Deskripsi Kupon', 'cols': 50, 'rows': 5, 'class': 'form-control form-50']) }}
			</td>
		</tr>
		<tr>
			<td>
				<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
			</td>
		</tr>
	</table>
{{ tag.close('form') }}
