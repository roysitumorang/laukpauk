{{ flashSession.output() }}
{{ tag.form(['action': action ~ (pagination.current > 1 ? '/page:' ~ pagination.current : '')]) }}
	<table class="table table-striped">
		<tr>
			<td>
				<b>Tipe :</b>
				{{ tag.selectField('type', types, city.type, []) }}
				<b>Nama :</b>
				{{ tag.inputText('name', city.name) }}
				<button type="submit" class="btn btn-primary">SIMPAN</button>
			</td>
		</tr>
	</table>
{{ tag.close('form') }}
{{ partial('partials/list_cities', ['pagination': pagination, 'pages': pages, 'province': province, 'cities': cities]) }}
