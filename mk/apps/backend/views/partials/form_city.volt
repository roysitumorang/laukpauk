{{ flashSession.output() }}
{{ tag.form(['action': action ~ (pagination.current > 1 ? '/page:' ~ pagination.current : '')]) }}
	<div class="mb-3">
		<b>Tipe :</b>
		{{ tag.selectField('type', types, city.type, ['class': 'form-select']) }}
		<b>Nama :</b>
		{{ tag.inputText('name', city.name, ['class': 'form-control']) }}
		<button type="submit" class="btn btn-primary">SIMPAN</button>
	</div>
{{ tag.close('form') }}
{{ partial('partials/list_cities', ['pagination': pagination, 'pages': pages, 'province': province, 'cities': cities]) }}
