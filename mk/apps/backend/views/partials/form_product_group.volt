{{ flashSession.output() }}
<form method="POST" action="{{ action }}">
	<table class="table table-striped">
		<tr>
			<td><strong>Nama:</strong></td>
			<td><input type="text" name="name" value="{{ productGroup.name }}" size="50" placeholder="Nama"></td>
		</tr>
		<tr>
			<td><strong>Link:</strong></td>
			<td><input type="text" name="url" value="{{ productGroup.url }}" size="50" placeholder="Link"></td>
		</tr>
		<tr>
			<td><strong>Tampilkan:</strong></td>
			<td>
				<input type="radio" name="published" value="1"{% if productGroup.published %} checked{% endif %}> Ya
				<input type="radio" name="published" value="0"{% if !productGroup.published %} checked{% endif %}> Tidak
			</td>
		</tr>
		<tr>
			<td colspan="2">
				<a type="button" href="/admin/product_groups" class="btn btn-outline-secondary"><i class="fa-solid fa-chevron-left"></i> Kembali</a>
				<button type="submit" class="btn btn-primary">SIMPAN</button>
			</td>
		</tr>
	</table>
</form>
