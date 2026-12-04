{{ flashSession.output() }}
{{ tag.form(['action': action]) }}
	<table class="table table-striped">
		<tr>
			<td>
				Bank<br>
				{{ tag.inputText('bank', bankAccount.bank, ['size': 10, 'maxlength': 10, 'placeholder': 'Bank']) }}
			</td>
		</tr>
		<tr>
			<td>
				Nomor Rekening<br>
				{{ tag.inputText('number', bankAccount.number, ['size': 15, 'maxlength': 15, 'placeholder': 'Nomor Rekening']) }}
			</td>
		</tr>
		<tr>
			<td>
				Nama Pemegang Rekening<br>
				{{ tag.inputText('holder', bankAccount.holder, ['size': 50, 'maxlength': 50, 'placeholder': 'Nama Pemegang Rekening']) }}
			</td>
		</tr>
		<tr>
			<td>
				Tampilkan<br>
				{{ tag.inputRadio('published', 1, ['checked': bankAccount.published ? true : null, 'id': 'published_' ~ 1]) }} Ya&nbsp;&nbsp;
				{{ tag.inputRadio('published', 0, ['checked': bankAccount.published ? null : true, 'id': 'published_' ~ 0]) }} Tidak
				<br>
				<i>Pilih "Ya" jika Anda ingin menampilkan jenis produk ini atau "Tidak" jika Anda tidak ingin menampilkan rekening ini</i>
			</td>
		</tr>
		<tr>
			<td>
				<a type="button" href="/admin/bank_accounts" class="btn btn-outline-secondary"><i class="fa-solid fa-chevron-left"></i> KEMBALI</a>
				<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
			</td>
		</tr>
	</table>
{{ tag.close('form') }}
